package feed

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

// alt_2: 压缩层用 sync.Pool 复用 gzip.Writer，且先采集响应再决定是否压缩。
var gzPool = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}

func compressible(ct string) bool {
	ct = strings.ToLower(ct)
	types := []string{"application/json", "text/", "application/javascript", "+json"}
	for _, t := range types {
		if strings.Contains(ct, t) {
			return true
		}
	}
	return false
}

type captureWriter struct {
	hdr  http.Header
	code int
	buf  bytes.Buffer
}

func (c *captureWriter) Header() http.Header         { return c.hdr }
func (c *captureWriter) WriteHeader(code int)        { c.code = code }
func (c *captureWriter) Write(p []byte) (int, error) { return c.buf.Write(p) }

func withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ae := strings.ToLower(r.Header.Get("Accept-Encoding"))
		if !strings.Contains(ae, "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		cw := &captureWriter{hdr: http.Header{}, code: http.StatusOK}
		next.ServeHTTP(cw, r)
		dst := w.Header()
		for k, vs := range cw.hdr {
			for _, v := range vs {
				dst.Add(k, v)
			}
		}
		dst.Set("Vary", "Accept-Encoding")
		dst.Del("Content-Length")
		if !compressible(cw.hdr.Get("Content-Type")) || cw.buf.Len() < GzipMinBytes {
			w.WriteHeader(cw.code)
			w.Write(cw.buf.Bytes())
			return
		}
		var out bytes.Buffer
		zw := gzPool.Get().(*gzip.Writer)
		zw.Reset(&out)
		zw.Write(cw.buf.Bytes())
		zw.Close()
		gzPool.Put(zw)
		dst.Set("Content-Encoding", "gzip")
		w.WriteHeader(cw.code)
		w.Write(out.Bytes())
	})
}
