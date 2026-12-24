package adminui

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestFilesAreCompressedAndCached(t *testing.T) {
	script := strings.Repeat("console.log('soseek');", 200)
	h := handler(fstest.MapFS{"index.html": {Data: []byte("<p>soseek</p>")}, "assets/a-1.js": {Data: []byte(script)}})
	get := func(path, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", "gzip")
		r.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := get("/admin/assets/a-1.js", "")
	z, err := gzip.NewReader(w.Body)
	if err != nil || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("%v %v", err, w.Header())
	}
	if b, _ := io.ReadAll(z); string(b) != script {
		t.Fatal("the script changed on the way")
	}
	// The page itself is always checked, so a new version shows up at once.
	w = get("/admin/", "")
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || w.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	if w = get("/admin/", w.Header().Get("ETag")); w.Code != 304 || w.Body.Len() != 0 {
		t.Fatalf("an unchanged page was sent again: %d", w.Code)
	}
	if w = get("/admin/missing.js", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := httptest.NewRecorder(); true {
		handler(fstest.MapFS{}).ServeHTTP(w, httptest.NewRequest("GET", "/admin/", nil))
		if w.Code != 503 {
			t.Fatal("a build without the console must say so", w.Code)
		}
	}
}
