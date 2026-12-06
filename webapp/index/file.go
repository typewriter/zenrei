package index

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"

	"github.com/klauspost/compress/zstd"
)

// magic starts an index file; bump the version when Index changes.
const magic = "ZENREI-INDEX 1\n"

// Save writes the index as magic followed by its gob encoding, compressed
// with zstd.
func (ix *Index) Save(w io.Writer) error {
	if _, err := io.WriteString(w, magic); err != nil {
		return err
	}
	z, err := zstd.NewWriter(w, zstd.WithEncoderLevel(zstd.SpeedBestCompression))
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(z).Encode(ix); err != nil {
		z.Close()
		return err
	}
	return z.Close()
}

func Load(path string) (*Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	head := make([]byte, len(magic))
	if _, err := io.ReadFull(r, head); err != nil || string(head) != magic {
		return nil, fmt.Errorf("%s: not a Zenrei index (version 1)", path)
	}
	z, err := zstd.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	ix := &Index{}
	if err := gob.NewDecoder(z).Decode(ix); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ix, nil
}
