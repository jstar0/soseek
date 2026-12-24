package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

func TestValidateURL(t *testing.T) {
	for _, raw := range []string{"https://cloud.example", "http://localhost:8080", "http://127.0.0.1:8080", "http://[::1]:8080"} {
		if _, err := ValidateURL(raw); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for _, raw := range []string{"http://cloud.example", "https://user:secret@cloud.example", "https://cloud.example?q=secret", "ftp://cloud.example", "http://localhost.evil.example", ""} {
		if _, err := ValidateURL(raw); err == nil {
			t.Errorf("accepted unsafe URL %s", raw)
		}
	}
}
func TestNeverRedirectAuthorization(t *testing.T) {
	gotTarget := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTarget = true
		t.Error("redirect target must not be contacted")
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			t.Error("missing authorization")
		}
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	c, _ := New(source.URL, "secret-token")
	var result any
	err := c.Do(context.Background(), "GET", "/v1/capabilities", nil, &result, nil)
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 307 {
		t.Fatalf("expected rejected redirect, got %v", err)
	}
	if gotTarget {
		t.Fatal("followed redirect")
	}
}
func TestErrorRedactionAndRetryAfter(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"code":"rate_limited","message":"token secret-token rejected"}}`)
	}))
	defer s.Close()
	c, _ := New(s.URL, "secret-token")
	var result any
	err := c.Do(context.Background(), "GET", "/v1/usage", nil, &result, nil)
	var ae *APIError
	if !errors.As(err, &ae) || ae.Detail.RetryAfterSeconds != 60 || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("unsafe/wrong API error: %v", err)
	}
}
func TestEventsCursor(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Last-Event-ID") != "9" {
			t.Error("missing event cursor")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": keepalive\n\nid: 10\nevent: step\ndata: {\ndata: \"status\":\"done\"}\n\n")
	}))
	defer s.Close()
	c, _ := New(s.URL, "secret-token")
	var got []core.Event
	err := c.Events(context.Background(), "run_1", 9, func(e core.Event) error { got = append(got, e); return nil })
	if err != nil || len(got) != 1 || got[0].ID != 10 || got[0].Type != "step" || !json.Valid(got[0].Data) {
		t.Fatalf("events: %#v, %v", got, err)
	}
}
func TestPendingPrivateAckAndExpiry(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	c, _ := New("https://cloud.example", "secret-token")
	p, err := NewPending(c, core.Request{Operation: "search", Query: "private query"})
	if err != nil {
		t.Fatal(err)
	}
	path, _ := pendingPath(p.ID)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "private query") || strings.Contains(string(b), "secret-token") {
		t.Fatal("pending omitted original request or saved token")
	}
	info, _ := os.Stat(path)
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("mode %v", info.Mode())
	}
	if err = Acknowledge(&p, "run_123"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(path)
	if strings.Contains(string(b), "private query") || !strings.Contains(string(b), "run_123") {
		t.Fatal("acknowledgement retained request body")
	}
	p2, err := NewPending(c, core.Request{Operation: "search", Query: "expired"})
	if err != nil {
		t.Fatal(err)
	}
	p2.CreatedAt = time.Now().Add(-25 * time.Hour)
	if err = SavePending(p2); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadPending(p2.ID); err == nil {
		t.Fatal("expired pending request accepted")
	}
	path2, _ := pendingPath(p2.ID)
	if _, err = os.Stat(path2); !os.IsNotExist(err) {
		t.Fatal("expired body not removed")
	}
}
func TestPrivateFilePermissionAndAtomicReplace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "token")
	if err := WriteSecret(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := WriteSecret(path, []byte("second")); err != nil {
		t.Fatal(err)
	}
	b, err := ReadPrivate(path)
	if err != nil || string(b) != "second" {
		t.Fatalf("read %q %v", b, err)
	}
	if runtime.GOOS != "windows" {
		if err = os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err = ReadPrivate(path); err == nil {
			t.Fatal("read world-readable secret")
		}
	}
}

func TestDiscoveryCacheIsScopedAndRevalidated(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("If-None-Match") == `"r1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"r1"`)
		fmt.Fprint(w, `{"revision":"r1"}`)
	}))
	defer s.Close()
	c, _ := New(s.URL, "first-token")
	var out any
	if err := c.Discovery(context.Background(), "/v1/capabilities", &out, false); err != nil {
		t.Fatal(err)
	}
	if err := c.Discovery(context.Background(), "/v1/capabilities", &out, false); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("fresh cache not used")
	}
	dir, _ := StateDir()
	files, err := filepath.Glob(filepath.Join(dir, "discovery", "*.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	b, _ := ReadPrivate(files[0])
	var cache discoveryCache
	_ = json.Unmarshal(b, &cache)
	cache.ExpiresAt = time.Now().Add(-time.Minute)
	if err = WritePrivate(files[0], cache); err != nil {
		t.Fatal(err)
	}
	if err = c.Discovery(context.Background(), "/v1/capabilities", &out, false); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("stale cache not revalidated")
	}
	other, _ := New(s.URL, "second-token")
	if err = other.Discovery(context.Background(), "/v1/capabilities", &out, false); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatal("discovery cache leaked between identities")
	}
	if err = c.Discovery(context.Background(), "/v1/capabilities", &out, true); err != nil {
		t.Fatal(err)
	}
	if calls != 4 {
		t.Fatal("explicit fresh did not bypass cache")
	}
}

func TestDirectConnectionBypassesOnlyItsOwnProxy(t *testing.T) {
	var upstreamCalls, proxyCalls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		if r.Header.Get("Authorization") != "Bearer fixture-token" {
			t.Error("missing token")
		}
		fmt.Fprint(w, `{"status":"ok"}`)
	}))
	defer upstream.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyCalls++
		http.Error(w, "unavailable proxy", http.StatusBadGateway)
	}))
	defer proxy.Close()
	original := http.DefaultTransport
	transport := original.(*http.Transport).Clone()
	proxyURL, _ := url.Parse(proxy.URL)
	transport.Proxy = http.ProxyURL(proxyURL)
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = original; transport.CloseIdleConnections() })
	viaProxy, err := New(upstream.URL, "fixture-token")
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]string
	if err = viaProxy.Do(context.Background(), "GET", "/v1/capabilities", nil, &result, nil); err == nil {
		t.Fatal("broken proxy unexpectedly succeeded")
	}
	if upstreamCalls != 0 || proxyCalls != 1 {
		t.Fatal("environment mode silently fell back to direct")
	}
	direct, err := NewWithConnection(upstream.URL, "fixture-token", "direct")
	if err != nil {
		t.Fatal(err)
	}
	if err = direct.Do(context.Background(), "GET", "/v1/capabilities", nil, &result, nil); err != nil {
		t.Fatal(err)
	}
	if upstreamCalls != 1 || proxyCalls != 1 || result["status"] != "ok" {
		t.Fatal("explicit direct request did not reach origin")
	}
	if transport.Proxy == nil {
		t.Fatal("changed shared default transport")
	}
	if _, err = NewWithConnection(upstream.URL, "fixture-token", "automatic"); err == nil {
		t.Fatal("unknown connection mode accepted")
	}
}

func TestConnectionConfigurationAndEnvironmentOverride(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("SOSEEK_URL", "")
	t.Setenv("SOSEEK_TOKEN_FILE", "")
	t.Setenv("SOSEEK_CONNECTION", "")
	dir, _ := ConfigDir()
	token := filepath.Join(dir, "token")
	if err := WriteSecret(token, []byte("fixture-token")); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Server: "https://example.org", TokenFile: token}
	if err := WritePrivate(filepath.Join(dir, "client.json"), cfg); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil || c.Connection != "environment" {
		t.Fatalf("old config compatibility: %v", err)
	}
	cfg.Connection = "direct"
	if err = WritePrivate(filepath.Join(dir, "client.json"), cfg); err != nil {
		t.Fatal(err)
	}
	c, err = Load()
	if err != nil || c.Connection != "direct" || c.HTTP.Transport.(*http.Transport).Proxy != nil {
		t.Fatalf("saved direct connection: %v", err)
	}
	t.Setenv("SOSEEK_CONNECTION", "environment")
	c, err = Load()
	if err != nil || c.Connection != "environment" {
		t.Fatalf("override: %v", err)
	}
	t.Setenv("SOSEEK_CONNECTION", "invalid")
	if _, err = Load(); err == nil {
		t.Fatal("invalid override accepted")
	}
}

// A request whose connection broke is sent again only when that cannot start a
// second task.
func TestBrokenConnectionIsRepeatedOnlyWhenSafe(t *testing.T) {
	previous := reconnectAfter
	reconnectAfter = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { reconnectAfter = previous })
	key := map[string]string{"Idempotency-Key": "the-same-key"}
	for _, test := range []struct {
		name, method string
		headers      map[string]string
		breaks       int // connections that break before one works
		cut          bool
		status       int
		calls        int
		ok           bool
	}{
		{name: "read", method: "GET", breaks: 2, calls: 3, ok: true},
		{name: "answer cut off", method: "GET", breaks: 1, cut: true, calls: 2, ok: true},
		{name: "submission with a key", method: "POST", headers: key, breaks: 2, calls: 3, ok: true},
		{name: "always broken", method: "POST", headers: key, breaks: 9, calls: 3},
		{name: "change without a key", method: "POST", breaks: 1, calls: 1},
		{name: "refused by the server", method: "POST", headers: key, status: 500, calls: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				mu.Lock()
				seen = append(seen, r.Header.Get("Idempotency-Key")+string(body))
				n := len(seen)
				mu.Unlock()
				if n <= test.breaks {
					if test.cut {
						w.Header().Set("Content-Length", "100")
						_, _ = w.Write([]byte(`{"a":`))
					}
					panic(http.ErrAbortHandler)
				}
				if test.status != 0 {
					w.WriteHeader(test.status)
				}
				_, _ = w.Write([]byte(`{"a":1}`))
			}))
			defer s.Close()
			c, err := New(s.URL, "token")
			if err != nil {
				t.Fatal(err)
			}
			// A kept connection that breaks is repeated by net/http itself.
			c.HTTP.Transport.(*http.Transport).DisableKeepAlives = true
			var body any
			if test.method == "POST" {
				body = map[string]int{"n": 1}
			}
			var out struct{ A int }
			err = c.Do(context.Background(), test.method, "/", body, &out, test.headers)
			if (err == nil) != test.ok || test.ok && out.A != 1 {
				t.Fatalf("result %v %v", out, err)
			}
			mu.Lock()
			defer mu.Unlock()
			if len(seen) != test.calls {
				t.Fatalf("%d requests, want %d", len(seen), test.calls)
			}
			for _, one := range seen {
				if one != seen[0] {
					t.Fatalf("a different request was sent: %q", seen)
				}
			}
		})
	}
}

func TestStoppedCommandIsNotRepeated(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		calls.Add(1)
		cancel()
		panic(http.ErrAbortHandler)
	}))
	defer s.Close()
	c, err := New(s.URL, "token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Run(ctx, "run_1"); err == nil || calls.Load() != 1 {
		t.Fatalf("%d requests, %v", calls.Load(), err)
	}
}
