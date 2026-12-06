package main

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/zstd"
)

// Responses smaller than this are sent uncompressed.
const minCompressSize = 256

var (
	// EncodeAll may be called concurrently.
	zstdFast, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault), zstd.WithEncoderConcurrency(1))
	zstdBest, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBestCompression), zstd.WithEncoderConcurrency(1))
	gzipPool    = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression); return w }}
)

// acceptedEncoding picks the content coding for r: "zstd", "gzip" or "".
func acceptedEncoding(r *http.Request) string {
	accepted := map[string]bool{}
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			q, _ = strconv.ParseFloat(v, 64)
		}
		accepted[name] = q > 0
	}
	for _, enc := range []string{"zstd", "gzip"} {
		if ok, listed := accepted[enc]; ok || (!listed && accepted["*"]) {
			return enc
		}
	}
	return ""
}

func gzipBytes(b []byte, level int) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, level)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

// writeCompressed writes body with status 200, compressed if the client
// accepts it and it is worth it. Content-Type must already be set.
func writeCompressed(w http.ResponseWriter, r *http.Request, body []byte) {
	h := w.Header()
	h.Add("Vary", "Accept-Encoding")
	if len(body) >= minCompressSize {
		switch acceptedEncoding(r) {
		case "zstd":
			body = zstdFast.EncodeAll(body, nil)
			h.Set("Content-Encoding", "zstd")
		case "gzip":
			var buf bytes.Buffer
			gw := gzipPool.Get().(*gzip.Writer)
			gw.Reset(&buf)
			gw.Write(body)
			gw.Close()
			gzipPool.Put(gw)
			body = buf.Bytes()
			h.Set("Content-Encoding", "gzip")
		}
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		w.Write(body)
	}
}
