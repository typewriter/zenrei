// Package index is Zenrei's read-only search index, replacing MongoDB.
//
// Names are kept in a front-coded dictionary sorted in byte order. The
// postings (where each name is used) are stored after one another in that
// same order, so all names that share a prefix map to a single contiguous run
// of postings. A posting is (file ID delta as uvarint, type byte, number of
// occurrences as uvarint). These encodings are what keep the index small in
// memory, and they cost almost nothing to decode. On disk the whole index is
// additionally compressed with zstd, and decompressed once when it is loaded.
package index

import (
	"container/heap"
	"encoding/binary"
	"sort"
	"strings"
)

// Name is a place where a name is used: one element of /v1/search.
type Name struct {
	Repository string
	Filename   string
	Type       int
	Name       string
}

// Count is the number of uses of a name: one element of /v1/suggest and
// /v1/counter. Type is always 0 (counts are not split by type).
type Count struct {
	Name  string
	Type  int
	Count int
}

type Index struct {
	Repos    []string
	FileRepo []uint32 // file ID -> index in Repos
	Files    Dict     // file ID -> path; files are sorted by (repository, path)
	Names    Dict     // name ID -> name; byte order
	Counts   []uint32 // name ID -> uses, test and spec files included
	PostOff  []uint32 // name ID -> offset in Post; len(Names)+1 entries
	Post     []byte   // postings, test and spec files excluded
	FoldPerm []uint32 // name IDs sorted by (strings.ToLower(name), name)
}

// Search returns up to limit uses of the names that start with prefix (case
// sensitive), ordered by name in byte order, then by repository and path.
// A use that occurs n times in a file is returned n times. Uses in test and
// spec files are excluded.
func (ix *Index) Search(prefix string, limit int) []Name {
	lo, hi := ix.Names.prefixRange(prefix)
	names := cursor{d: &ix.Names}
	files := cursor{d: &ix.Files}
	var out []Name
	for id := lo; id < hi && len(out) < limit; id++ {
		p, end := int(ix.PostOff[id]), int(ix.PostOff[id+1])
		file := 0
		for p < end && len(out) < limit {
			delta, l := binary.Uvarint(ix.Post[p:])
			p += l
			typ := int(ix.Post[p])
			p++
			occurrences, l := binary.Uvarint(ix.Post[p:])
			p += l
			file += int(delta)

			n := Name{ix.Repos[ix.FileRepo[file]], files.get(file), typ, names.get(id)}
			for k := uint64(0); k < occurrences && len(out) < limit; k++ {
				out = append(out, n)
			}
		}
	}
	return out
}

// Suggest returns the k most used names that start with prefix, ignoring
// case, most used first (ties in byte order of the name).
func (ix *Index) Suggest(prefix string, k int) []Count {
	lo, hi := ix.foldRange(strings.ToLower(prefix))
	h := make(topK, 0, k)
	for _, id := range ix.FoldPerm[lo:hi] {
		e := entry{id, ix.Counts[id]}
		if len(h) < k {
			heap.Push(&h, e)
		} else if k > 0 && h.less(h[0], e) {
			h[0] = e
			heap.Fix(&h, 0)
		}
	}
	sort.Slice(h, func(i, j int) bool { return h.less(h[j], h[i]) })
	var out []Count
	for _, e := range h {
		out = append(out, Count{ix.Names.Get(int(e.id)), 0, int(e.count)})
	}
	return out
}

// Counter returns the counts of the names equal to one of names, in byte
// order of the name. Names that are not in the index are left out.
func (ix *Index) Counter(names []string) []Count {
	names = append([]string(nil), names...)
	sort.Strings(names)
	var out []Count
	for i, n := range names {
		if i > 0 && names[i-1] == n {
			continue
		}
		id := ix.Names.lowerBound(n)
		if id < ix.Names.N && ix.Names.Get(id) == n {
			out = append(out, Count{n, 0, int(ix.Counts[id])})
		}
	}
	return out
}

// foldRange returns the positions [lo, hi) in FoldPerm of the names whose
// lower case form starts with prefix, which must already be lower case.
func (ix *Index) foldRange(prefix string) (int, int) {
	fold := func(i int) string { return strings.ToLower(ix.Names.Get(int(ix.FoldPerm[i]))) }
	n := len(ix.FoldPerm)
	lo := sort.Search(n, func(i int) bool { return fold(i) >= prefix })
	hi := lo + sort.Search(n-lo, func(i int) bool { return !strings.HasPrefix(fold(lo+i), prefix) })
	return lo, hi
}

type entry struct {
	id    uint32
	count uint32
}

// topK is a min-heap: its root is the entry to evict first.
type topK []entry

// less reports whether a ranks below b: fewer uses, or as many and a later name.
func (topK) less(a, b entry) bool {
	if a.count != b.count {
		return a.count < b.count
	}
	return a.id > b.id
}
func (h topK) Len() int           { return len(h) }
func (h topK) Less(i, j int) bool { return h.less(h[i], h[j]) }
func (h topK) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *topK) Push(x any)        { *h = append(*h, x.(entry)) }
func (h *topK) Pop() any {
	old := *h
	e := old[len(old)-1]
	*h = old[:len(old)-1]
	return e
}
