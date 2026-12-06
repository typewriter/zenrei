package index

import (
	"encoding/binary"
	"sort"
	"strings"
)

// restartInterval is the number of keys per front-coded block. The first key
// of every block is stored in full (a "restart point", as in LevelDB/RocksDB
// blocks and Lucene's term dictionary), the rest as (shared prefix length,
// suffix).
const restartInterval = 16

// Dict is an immutable, front-coded list of strings addressed by ordinal.
// When the keys were added in sorted order it also supports binary search.
type Dict struct {
	Data     []byte
	Restarts []uint32 // offset in Data of each block
	N        int
}

func buildDict(keys []string) Dict {
	d := Dict{N: len(keys)}
	prev := ""
	for i, k := range keys {
		shared := 0
		if i%restartInterval == 0 {
			d.Restarts = append(d.Restarts, uint32(len(d.Data)))
		} else {
			for shared < len(prev) && shared < len(k) && prev[shared] == k[shared] {
				shared++
			}
		}
		d.Data = binary.AppendUvarint(d.Data, uint64(shared))
		d.Data = binary.AppendUvarint(d.Data, uint64(len(k)-shared))
		d.Data = append(d.Data, k[shared:]...)
		prev = k
	}
	return d
}

// next decodes the entry at offset p into key (which must hold the previous
// key of the block) and returns the new key and the offset of the next entry.
func (d *Dict) next(p int, key []byte) ([]byte, int) {
	shared, l := binary.Uvarint(d.Data[p:])
	p += l
	suffix, l := binary.Uvarint(d.Data[p:])
	p += l
	key = append(key[:shared], d.Data[p:p+int(suffix)]...)
	return key, p + int(suffix)
}

// Get returns the key with ordinal i.
func (d *Dict) Get(i int) string {
	p := int(d.Restarts[i/restartInterval])
	var key []byte
	for j := 0; j <= i%restartInterval; j++ {
		key, p = d.next(p, key)
	}
	return string(key)
}

// firstKey returns the (fully stored) first key of block b without copying.
func (d *Dict) firstKey(b int) []byte {
	p := int(d.Restarts[b])
	_, l := binary.Uvarint(d.Data[p:])
	p += l
	suffix, l := binary.Uvarint(d.Data[p:])
	p += l
	return d.Data[p : p+int(suffix)]
}

// lowerBound returns the first ordinal whose key is >= k. Keys must be sorted.
func (d *Dict) lowerBound(k string) int {
	b := sort.Search(len(d.Restarts), func(i int) bool { return string(d.firstKey(i)) > k }) - 1
	if b < 0 {
		return 0
	}
	i := b * restartInterval
	p := int(d.Restarts[b])
	var key []byte
	for ; i < d.N && i < (b+1)*restartInterval; i++ {
		key, p = d.next(p, key)
		if string(key) >= k {
			return i
		}
	}
	return i
}

// prefixRange returns the ordinals [lo, hi) of the keys starting with prefix.
// Keys must be sorted.
func (d *Dict) prefixRange(prefix string) (int, int) {
	lo := d.lowerBound(prefix)
	hi := lo + sort.Search(d.N-lo, func(i int) bool { return !strings.HasPrefix(d.Get(lo+i), prefix) })
	return lo, hi
}

// cursor caches the last decoded block, for reading ordinals that are mostly
// close to each other.
type cursor struct {
	d     *Dict
	block int
	keys  []string
}

func (c *cursor) get(i int) string {
	b := i / restartInterval
	if c.keys == nil || c.block != b {
		c.block = b
		c.keys = c.keys[:0]
		p := int(c.d.Restarts[b])
		var key []byte
		for j := b * restartInterval; j < c.d.N && j < (b+1)*restartInterval; j++ {
			key, p = c.d.next(p, key)
			c.keys = append(c.keys, string(key))
		}
	}
	return c.keys[i%restartInterval]
}
