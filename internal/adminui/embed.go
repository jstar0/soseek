// Package adminui serves the bundled management UI from the server binary.
package adminui

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
)

//go:embed dist
var files embed.FS

type asset struct {
	once       sync.Once
	plain, zip []byte
	kind, tag  string
}

// load prepares a file on first use and keeps it, so a page view costs no
// repeated compression.
func (a *asset) load(root fs.FS, name string) {
	a.once.Do(func() {
		a.plain, _ = fs.ReadFile(root, name)
		sum := sha256.Sum256(a.plain)
		a.tag = `"` + hex.EncodeToString(sum[:8]) + `"`
		if a.kind = mime.TypeByExtension(path.Ext(name)); a.kind == "" {
			a.kind = "application/octet-stream"
		}
		if strings.HasSuffix(name, ".woff2") || strings.HasSuffix(name, ".png") {
			return // already compressed
		}
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		_, _ = w.Write(a.plain)
		_ = w.Close()
		if b.Len() < len(a.plain) {
			a.zip = b.Bytes()
		}
	})
}

func Handler() http.Handler {
	root, _ := fs.Sub(files, "dist")
	return handler(root)
}

func handler(root fs.FS) http.Handler {
	assets := map[string]*asset{}
	_ = fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			assets[name] = &asset{}
		}
		return nil
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		name := strings.TrimPrefix(r.URL.Path, "/admin/")
		if name == "" {
			name = "index.html"
			if assets[name] == nil {
				http.Error(w, "The console is not part of this build. Run scripts/build-web.sh and compile again, or use a release.\n控制台尚未构建。请运行 scripts/build-web.sh 并重新编译。", http.StatusServiceUnavailable)
				return
			}
		}
		a := assets[name]
		if a == nil {
			http.NotFound(w, r)
			return
		}
		a.load(root, name)
		h.Set("Content-Type", a.kind)
		h.Set("ETag", a.tag)
		h.Set("Vary", "Accept-Encoding")
		// Built files carry a hash of their content in the name.
		if strings.HasPrefix(name, "assets/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		if r.Header.Get("If-None-Match") == a.tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		body := a.plain
		if a.zip != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
			body = a.zip
		}
		if r.Method != http.MethodHead {
			_, _ = w.Write(body)
		}
	})
}
