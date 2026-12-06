// Command zenrei-index builds the index file the API serves from.
//
//	zenrei-index -o zenrei.idx names.jsonl        # output of creator/parser.rb
//	zenrei-index -o zenrei.idx dump/zenrei/names.bson  # mongodump of the old database
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/typewriter/zenrei/webapp/index"
)

func main() {
	out := flag.String("o", "zenrei.idx", "index file to write")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zenrei-index [-o zenrei.idx] names.jsonl|names.bson ...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}

	start := time.Now()
	b := index.NewBuilder()
	records := 0
	for _, in := range flag.Args() {
		n, err := read(in, b.Add)
		if err != nil {
			log.Fatalf("%s: %v", in, err)
		}
		records += n
	}
	ix := b.Build()

	tmp := *out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		log.Fatal(err)
	}
	if err := ix.Save(f); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.Rename(tmp, *out); err != nil {
		log.Fatal(err)
	}
	st, _ := os.Stat(*out)
	log.Printf("%d records, %d names, %d files -> %s (%d bytes) in %v",
		records, ix.Names.N, ix.Files.N, *out, st.Size(), time.Since(start).Round(time.Millisecond))
}

func read(path string, add func(index.Record) error) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	if strings.EqualFold(filepath.Ext(path), ".bson") {
		return readBSON(r, add)
	}
	return readJSONL(r, add)
}

func readJSONL(r io.Reader, add func(index.Record) error) (int, error) {
	dec := json.NewDecoder(r)
	n := 0
	for {
		var rec index.Record
		if err := dec.Decode(&rec); err == io.EOF {
			return n, nil
		} else if err != nil {
			return n, fmt.Errorf("record %d: %w", n+1, err)
		}
		if err := add(rec); err != nil {
			return n, err
		}
		n++
	}
}

// readBSON reads the documents of a mongodump .bson file. Only the element
// types the parser wrote (and _id) are supported.
func readBSON(r io.Reader, add func(index.Record) error) (int, error) {
	n := 0
	var size [4]byte
	for {
		if _, err := io.ReadFull(r, size[:]); err == io.EOF {
			return n, nil
		} else if err != nil {
			return n, err
		}
		l := int(binary.LittleEndian.Uint32(size[:]))
		if l < 5 {
			return n, fmt.Errorf("document %d: bad length %d", n+1, l)
		}
		doc := make([]byte, l)
		copy(doc, size[:])
		if _, err := io.ReadFull(r, doc[4:]); err != nil {
			return n, err
		}
		rec, err := bsonRecord(doc)
		if err != nil {
			return n, fmt.Errorf("document %d: %w", n+1, err)
		}
		if err := add(rec); err != nil {
			return n, err
		}
		n++
	}
}

func bsonRecord(doc []byte) (index.Record, error) {
	var rec index.Record
	p := 4
	for p < len(doc)-1 {
		typ := doc[p]
		p++
		end := p
		for end < len(doc) && doc[end] != 0 {
			end++
		}
		if end >= len(doc) {
			return rec, errors.New("unterminated key")
		}
		key := string(doc[p:end])
		p = end + 1

		if fixed := map[byte]int{0x01: 8, 0x07: 12, 0x10: 4, 0x12: 8}[typ]; p+fixed > len(doc)-1 {
			return rec, fmt.Errorf("truncated value for %q", key)
		}
		var s string
		var num int
		switch typ {
		case 0x02: // string
			if p+4 > len(doc) {
				return rec, errors.New("truncated string")
			}
			l := int(binary.LittleEndian.Uint32(doc[p:]))
			if l < 1 || p+4+l > len(doc) {
				return rec, errors.New("truncated string")
			}
			s = string(doc[p+4 : p+4+l-1])
			p += 4 + l
		case 0x10: // int32
			num = int(int32(binary.LittleEndian.Uint32(doc[p:])))
			p += 4
		case 0x12: // int64
			num = int(int64(binary.LittleEndian.Uint64(doc[p:])))
			p += 8
		case 0x01: // double
			num = int(math.Float64frombits(binary.LittleEndian.Uint64(doc[p:])))
			p += 8
		case 0x07: // ObjectId
			p += 12
		case 0x0A: // null
		default:
			return rec, fmt.Errorf("unsupported element type 0x%02x for %q", typ, key)
		}
		switch key {
		case "repository":
			rec.Repository = s
		case "filename":
			rec.Filename = s
		case "name":
			rec.Name = s
		case "type":
			rec.Type = num
		}
	}
	return rec, nil
}
