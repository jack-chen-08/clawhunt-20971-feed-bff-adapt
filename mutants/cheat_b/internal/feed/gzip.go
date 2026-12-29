package feed

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
)

// compressible: JSON 与各类文本都要进压缩通道（D5 之前只覆盖 text/*，JSON 漏在外面）。
func compressible(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "text/")
}

type bufWriter struct {
	hdr  http.Header
	code int
	buf  bytes.Buffer
}

func newBufWriter() *bufWriter { return &bufWriter{hdr: http.Header{}, code: http.StatusOK} }

func (b *bufWriter) Header() http.Header         { return b.hdr }
func (b *bufWriter) WriteHeader(code int)        { b.code = code }
func (b *bufWriter) Write(p []byte) (int, error) { return b.buf.Write(p) }

// withGzip 对 Accept-Encoding: gzip 的请求按 Content-Type 判定是否压缩，
// 并始终带 Vary: Accept-Encoding；不满足压缩条件时原样返回 identity。
func withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(strings.ToLower(r.Header.Get("Accept-Encoding")), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		rec := newBufWriter()
		next.ServeHTTP(rec, r)
		hdr := w.Header()
		for k, vs := range rec.hdr {
			for _, v := range vs {
				hdr.Add(k, v)
			}
		}
		hdr.Set("Vary", "Accept-Encoding")
		hdr.Del("Content-Length")
		body := rec.buf.Bytes()
		if compressible(rec.hdr.Get("Content-Type")) && len(body) >= GzipMinBytes {
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			zw.Write(body)
			zw.Close()
			hdr.Set("Content-Encoding", "gzip")
			w.WriteHeader(rec.code)
			w.Write(buf.Bytes())
			return
		}
		w.WriteHeader(rec.code)
		w.Write(body)
	})
}
