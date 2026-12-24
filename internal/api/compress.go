package api

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

var writers = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(io.Discard, 5); return w }}

const minCompressed = 1024

// compressed shortens JSON answers for clients that accept gzip. Small answers
// and event streams pass through unchanged.
func compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || strings.HasSuffix(r.URL.Path, "/events") || strings.HasPrefix(r.URL.Path, "/admin/assets/") {
			next.ServeHTTP(w, r)
			return
		}
		c := &compressor{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(c, r)
		c.close() // not after a panic: the caller then answers with an error
	})
}

type compressor struct {
	http.ResponseWriter
	status int
	held   []byte
	gz     *gzip.Writer
	plain  bool
}

func (c *compressor) WriteHeader(status int) { c.status = status }

func (c *compressor) Write(b []byte) (int, error) {
	if c.gz != nil {
		return c.gz.Write(b)
	}
	if c.plain {
		return c.ResponseWriter.Write(b)
	}
	c.held = append(c.held, b...)
	if len(c.held) < minCompressed {
		return len(b), nil
	}
	h := c.Header()
	if h.Get("Content-Encoding") != "" || !(strings.HasPrefix(h.Get("Content-Type"), "application/json") || strings.HasPrefix(h.Get("Content-Type"), "text/")) {
		return len(b), c.release()
	}
	h.Set("Content-Encoding", "gzip")
	h.Add("Vary", "Accept-Encoding")
	h.Del("Content-Length")
	c.ResponseWriter.WriteHeader(c.status)
	c.gz = writers.Get().(*gzip.Writer)
	c.gz.Reset(c.ResponseWriter)
	_, err := c.gz.Write(c.held)
	c.held = nil
	return len(b), err
}

func (c *compressor) release() error {
	c.plain = true
	c.ResponseWriter.WriteHeader(c.status)
	_, err := c.ResponseWriter.Write(c.held)
	c.held = nil
	return err
}

func (c *compressor) close() {
	switch {
	case c.gz != nil:
		_ = c.gz.Close()
		writers.Put(c.gz)
	case !c.plain:
		_ = c.release()
	}
}
