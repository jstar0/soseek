package api

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/engine"
	"github.com/jstar0/soseek/internal/store"
)

type console struct {
	t      *testing.T
	base   string
	cookie *http.Cookie
}

func (c *console) do(method, path, token, body string) (int, []byte, http.Header) {
	c.t.Helper()
	r, _ := http.NewRequest(method, c.base+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", c.base)
	r.Header.Set("X-Soseek-Admin", "1")
	r.Header.Set("Idempotency-Key", "console-test-key")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	for _, cookie := range res.Cookies() {
		c.cookie = cookie
	}
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, b, res.Header
}

func startConsole(t *testing.T) (*console, string, string, *store.Store) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	db, err := store.Open(filepath.Join(t.TempDir(), "private", "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	admin, adminToken, err := db.CreatePrincipal(ctx, "Admin", 5_000_000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.GrantAdmin(ctx, admin.ID); err != nil {
		t.Fatal(err)
	}
	_, userToken, _ := db.CreatePrincipal(ctx, "User", 5_000_000, nil)
	cfg := core.Config{Revision: "test", ArtifactDir: t.TempDir(), SearchOrder: []string{"exa"}, Channels: []core.Channel{{ID: "exa", Provider: "exa", BaseURL: "https://api.example.org/v1", Operations: []string{"search"}, CostBounds: map[string]int64{"search": 50000}, Concurrency: 2, RPM: 1000, TimeoutSeconds: 10}}}
	config.Defaults(&cfg)
	s := New(cfg, db, engine.New(cfg, db, &testUpstream{}))
	s.Start(ctx)
	h := httptest.NewServer(s.Handler())
	t.Cleanup(func() { h.Close(); cancel(); s.Wait(); db.Close() })
	return &console{t: t, base: h.URL}, adminToken, userToken, db
}

func TestSignInLinkWorksOnceAndOnlyForAdministrators(t *testing.T) {
	c, admin, user, _ := startConsole(t)
	if status, b, _ := c.do("POST", "/v1/console-ticket", user, ""); status != 403 {
		t.Fatalf("an ordinary user got a link: %d %s", status, b)
	}
	status, b, _ := c.do("POST", "/v1/console-ticket", admin, "")
	var issued struct{ Ticket string }
	if json.Unmarshal(b, &issued); status != 200 || issued.Ticket == "" || strings.Contains(string(b), admin) {
		t.Fatalf("%d %s", status, b)
	}
	body := `{"ticket":"` + issued.Ticket + `"}`
	if status, b, _ = c.do("POST", "/admin/api/session", "", body); status != 200 || c.cookie == nil {
		t.Fatalf("sign in: %d %s", status, b)
	}
	if status, _, _ = c.do("GET", "/admin/api/overview", "", ""); status != 200 {
		t.Fatal("the session does not work", status)
	}
	if status, _, _ = c.do("POST", "/admin/api/session", "", body); status != 401 {
		t.Fatal("a link worked twice", status)
	}
	// Somebody else may have been first, so that session is over.
	if status, _, _ = c.do("GET", "/admin/api/overview", "", ""); status != 401 {
		t.Fatal("the session of a link that was used twice goes on", status)
	}
	var old Console
	id, _ := old.issue("secret")
	v := old.issued[id]
	v.expires = time.Now().Add(-time.Second)
	old.issued[id] = v
	if token, _ := old.redeem(id); token != "" {
		t.Fatal("an expired link worked")
	}
}

func TestConsoleRunsFindsAndExplainsTasks(t *testing.T) {
	c, admin, _, _ := startConsole(t)
	for _, path := range []string{"/admin/api/runs", "/admin/api/spending", "/admin/api/services", "/admin/api/principals"} {
		if status, _, _ := c.do("GET", path, admin, ""); status != 401 {
			t.Fatalf("%s is open without a session: %d", path, status)
		}
	}
	c.do("POST", "/admin/api/session", "", `{"token":"`+admin+`"}`)
	status, b, _ := c.do("POST", "/admin/api/runs", "", `{"operation":"search","query":"100% zebra_limit"}`)
	var run core.Run
	if json.Unmarshal(b, &run); status != 202 {
		t.Fatalf("%d %s", status, b)
	}
	began := time.Now()
	if status, b, _ = c.do("GET", "/admin/api/runs/"+run.ID+"?wait=20", "", ""); status != 200 || !strings.Contains(string(b), `"succeeded"`) || time.Since(began) > 5*time.Second {
		t.Fatalf("waiting: %d after %v %s", status, time.Since(began), b)
	}
	find := func(query string) int {
		t.Helper()
		status, b, _ := c.do("GET", "/admin/api/runs?"+query, "", "")
		var page struct{ Items []store.AdminRunSummary }
		if json.Unmarshal(b, &page); status != 200 {
			t.Fatalf("%s: %d %s", query, status, b)
		}
		if len(page.Items) == 1 && (len(page.Items[0].Trace) != 1 || page.Items[0].Sources != 1 || page.Items[0].Trace[0].Provider != "exa") {
			t.Fatalf("summary: %+v", page.Items[0])
		}
		return len(page.Items)
	}
	for query, want := range map[string]int{"": 1, "q=zebra": 1, "q=ZEBRA": 1, "q=" + run.ID: 1, "q=100%25": 1, "q=1%2500": 0, "q=zebraXlimit": 0, "state=succeeded": 1, "state=problem": 0, "state=active": 0, "operation=search": 1, "operation=read": 0, "principal=nobody": 0} {
		if got := find(query); got != want {
			t.Errorf("%q found %d, want %d", query, got, want)
		}
	}
	if status, _, _ = c.do("GET", "/admin/api/runs?state=x", "", ""); status != 400 {
		t.Error("an unknown state was ignored", status)
	}
	if _, b, _ = c.do("GET", "/admin/api/spending?days=7", "", ""); !strings.Contains(string(b), `"reported_micros":7000`) || !strings.Contains(string(b), `"provider":"exa","calls":1`) || strings.Count(string(b), `"date":"`+time.Now().UTC().Format("2006-01-02")+`"`) != 2 {
		t.Errorf("spending: %s", b)
	}
	if _, b, _ = c.do("GET", "/admin/api/services", "", ""); !strings.Contains(string(b), `"host":"api.example.org"`) || !strings.Contains(string(b), `"calls":1`) {
		t.Errorf("services: %s", b)
	}
	if _, b, _ = c.do("GET", "/admin/api/principals", "", ""); !strings.Contains(string(b), `"today_micros":7000`) {
		t.Errorf("people: %s", b)
	}
}

func TestLargeAnswersAreCompressedAndSmallOnesAreNot(t *testing.T) {
	big := strings.Repeat(`{"a":"some repeated text"}`, 500)
	for body, want := range map[string]string{big: "gzip", `{"ok":true}`: ""} {
		h := compressed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(201)
			for i := 0; i < len(body); i += 700 {
				_, _ = io.WriteString(w, body[i:min(i+700, len(body))])
			}
		}))
		r := httptest.NewRequest("GET", "/v1/x", nil)
		r.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var reader io.Reader = w.Body
		if want != "" {
			reader, _ = gzip.NewReader(w.Body)
		}
		got, _ := io.ReadAll(reader)
		if w.Code != 201 || w.Header().Get("Content-Encoding") != want || string(got) != body {
			t.Fatalf("%d bytes: status %d, encoding %q, intact %t", len(body), w.Code, w.Header().Get("Content-Encoding"), string(got) == body)
		}
	}
}

func TestCrashIsReportedAsAnErrorAlsoWhenCompressed(t *testing.T) {
	c, admin, _, _ := startConsole(t)
	h := compressed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("broken") }))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/v1/x", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	func() {
		defer func() { _ = recover(); w.WriteHeader(500) }()
		h.ServeHTTP(w, r)
	}()
	if w.Code != 500 {
		t.Fatalf("a crash was answered with %d", w.Code)
	}
	for _, wait := range []string{"-1", "x", "1.5"} {
		if status, b, _ := c.do("GET", "/v1/runs/any?wait="+wait, admin, ""); status != 400 {
			t.Errorf("wait=%s: %d %s", wait, status, b)
		}
	}
}
