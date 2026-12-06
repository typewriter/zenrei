package index

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Record is one use of a name, as the parser emits it.
type Record struct {
	Repository string `json:"repository"`
	Filename   string `json:"filename"`
	Type       int    `json:"type"`
	Name       string `json:"name"`
}

// isTest reports whether uses in the file are left out of Search, as the
// MongoDB query did with the regular expression /test\/|spec\//.
func isTest(filename string) bool {
	return strings.Contains(filename, "test/") || strings.Contains(filename, "spec/")
}

type fileKey struct{ repo, path string }

type postingKey struct {
	file uint32 // temporary file ID, in order of first appearance
	typ  uint8
}

type nameStats struct {
	count    uint32
	postings map[postingKey]uint32 // -> occurrences
}

type Builder struct {
	fileIDs map[fileKey]uint32
	files   []fileKey
	names   map[string]*nameStats
}

func NewBuilder() *Builder {
	return &Builder{fileIDs: map[fileKey]uint32{}, names: map[string]*nameStats{}}
}

func (b *Builder) Add(r Record) error {
	if r.Type < 0 || r.Type > 255 {
		return fmt.Errorf("type %d of %q in %s/%s is out of range", r.Type, r.Name, r.Repository, r.Filename)
	}
	s := b.names[r.Name]
	if s == nil {
		s = &nameStats{}
		b.names[r.Name] = s
	}
	s.count++
	if isTest(r.Filename) {
		return nil
	}
	fk := fileKey{r.Repository, r.Filename}
	f, ok := b.fileIDs[fk]
	if !ok {
		f = uint32(len(b.files))
		b.fileIDs[fk] = f
		b.files = append(b.files, fk)
	}
	if s.postings == nil {
		s.postings = map[postingKey]uint32{}
	}
	s.postings[postingKey{f, uint8(r.Type)}]++
	return nil
}

func (b *Builder) Build() *Index {
	ix := &Index{}

	// Files, sorted by (repository, path); tmp maps temporary IDs to final ones.
	order := make([]uint32, len(b.files))
	for i := range order {
		order[i] = uint32(i)
	}
	slices.SortFunc(order, func(x, y uint32) int {
		fx, fy := b.files[x], b.files[y]
		return cmp.Or(strings.Compare(fx.repo, fy.repo), strings.Compare(fx.path, fy.path))
	})
	tmp := make([]uint32, len(b.files))
	paths := make([]string, len(b.files))
	for id, t := range order {
		tmp[t] = uint32(id)
		f := b.files[t]
		if len(ix.Repos) == 0 || ix.Repos[len(ix.Repos)-1] != f.repo {
			ix.Repos = append(ix.Repos, f.repo)
		}
		ix.FileRepo = append(ix.FileRepo, uint32(len(ix.Repos)-1))
		paths[id] = f.path
	}
	ix.Files = buildDict(paths)

	// Names in byte order, each followed by its postings.
	names := make([]string, 0, len(b.names))
	for n := range b.names {
		names = append(names, n)
	}
	sort.Strings(names)
	ix.Names = buildDict(names)
	ix.Counts = make([]uint32, len(names))
	ix.PostOff = make([]uint32, len(names)+1)
	type posting struct {
		file        uint32
		typ         uint8
		occurrences uint32
	}
	var ps []posting
	for id, n := range names {
		s := b.names[n]
		ix.Counts[id] = s.count
		ix.PostOff[id] = uint32(len(ix.Post))
		ps = ps[:0]
		for k, occ := range s.postings {
			ps = append(ps, posting{tmp[k.file], k.typ, occ})
		}
		slices.SortFunc(ps, func(x, y posting) int { return cmp.Or(cmp.Compare(x.file, y.file), cmp.Compare(x.typ, y.typ)) })
		prev := uint32(0)
		for _, p := range ps {
			ix.Post = binary.AppendUvarint(ix.Post, uint64(p.file-prev))
			ix.Post = append(ix.Post, p.typ)
			ix.Post = binary.AppendUvarint(ix.Post, uint64(p.occurrences))
			prev = p.file
		}
	}
	ix.PostOff[len(names)] = uint32(len(ix.Post))

	// Name IDs in case-insensitive order, for Suggest.
	lower := make([]string, len(names))
	for i, n := range names {
		lower[i] = strings.ToLower(n)
	}
	ix.FoldPerm = make([]uint32, len(names))
	for i := range ix.FoldPerm {
		ix.FoldPerm[i] = uint32(i)
	}
	// Stable on byte-ordered IDs, so ties stay in byte order.
	slices.SortStableFunc(ix.FoldPerm, func(x, y uint32) int { return strings.Compare(lower[x], lower[y]) })
	return ix
}
