package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/klauspost/compress/gzip"
)

//go:embed all:frontend/dist
var dist embed.FS

// asset is one file of the frontend, kept in memory in every encoding worth
// sending, compressed once at startup with the best ratio.
type asset struct {
	contentType  string
	cacheControl string
	etag         string
	encodings    map[string][]byte // "" (identity), "zstd", "gzip"
}

type static map[string]*asset

func newStatic() (static, error) {
	root, err := fs.Sub(dist, "frontend/dist")
	if err != nil {
		return nil, err
	}
	s := static{}
	err = fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		a := &asset{
			contentType:  mime.TypeByExtension(path.Ext(p)),
			cacheControl: "no-cache",
			etag:         hex.EncodeToString(sum[:8]),
			encodings:    map[string][]byte{"": body},
		}
		if a.contentType == "" {
			a.contentType = http.DetectContentType(body)
		}
		// Vite puts content-hashed file names under assets/.
		if strings.HasPrefix(p, "assets/") {
			a.cacheControl = "public, max-age=31536000, immutable"
		}
		if compressible(a.contentType) {
			for enc, b := range map[string][]byte{
				"zstd": zstdBest.EncodeAll(body, nil),
				"gzip": gzipBytes(body, gzip.BestCompression),
			} {
				if len(b) < len(body)*9/10 {
					a.encodings[enc] = b
				}
			}
		}
		s["/"+p] = a
		return nil
	})
	if err == nil && s["/index.html"] == nil {
		err = fs.ErrNotExist
	}
	return s, err
}

func compressible(contentType string) bool {
	return strings.HasPrefix(contentType, "text/") ||
		strings.Contains(contentType, "javascript") ||
		strings.Contains(contentType, "json") ||
		strings.Contains(contentType, "svg") ||
		strings.Contains(contentType, "icon")
}

func (s static) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if strings.HasSuffix(p, "/") {
		p += "index.html"
	}
	a := s[p]
	if a == nil {
		http.NotFound(w, r)
		return
	}
	enc := ""
	if len(a.encodings) > 1 {
		w.Header().Add("Vary", "Accept-Encoding")
		if e := acceptedEncoding(r); a.encodings[e] != nil {
			enc = e
		}
	}
	h := w.Header()
	h.Set("Content-Type", a.contentType)
	h.Set("Cache-Control", a.cacheControl)
	if enc != "" {
		h.Set("Content-Encoding", enc)
		h.Set("ETag", `"`+a.etag+"-"+enc+`"`)
	} else {
		h.Set("ETag", `"`+a.etag+`"`)
	}
	// Handles HEAD, If-None-Match and Range.
	http.ServeContent(w, r, p, time.Time{}, bytes.NewReader(a.encodings[enc]))
}
