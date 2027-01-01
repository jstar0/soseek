package server

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/store"
)

func start(t *testing.T, o Options) (*store.Store, string, <-chan error) {
	t.Helper()
	cfg := core.Config{Listen: "127.0.0.1:0", Database: filepath.Join(t.TempDir(), "state", "s.db"), ArtifactDir: t.TempDir()}
	config.Defaults(&cfg)
	db, err := store.Open(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ready := make(chan string, 1)
	o.Ready = func(a net.Addr) error { ready <- a.String(); return nil }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, db, o) }()
	t.Cleanup(cancel)
	return db, <-ready, done
}

func TestIdleServiceStopsButNotDuringUse(t *testing.T) {
	_, address, done := start(t, Options{Idle: 300 * time.Millisecond})
	for i := 0; i < 5; i++ {
		time.Sleep(150 * time.Millisecond)
		resp, err := http.Get("http://" + address + "/healthz")
		if err != nil {
			t.Fatalf("stopped while in use: %v", err)
		}
		resp.Body.Close()
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("an unused service kept running")
	}
}

func TestAnOpenPageKeepsTheServiceLonger(t *testing.T) {
	const idle = 400 * time.Millisecond
	db, address, done := start(t, Options{Idle: idle})
	p, token, err := db.CreatePrincipal(context.Background(), "p", 5_000_000, nil)
	if err == nil {
		err = db.GrantAdmin(context.Background(), p.ID)
	}
	if err != nil {
		t.Fatal(err)
	}
	send := func(method, path, body string, cookies ...*http.Cookie) *http.Response {
		t.Helper()
		r, _ := http.NewRequest(method, "http://"+address+path, strings.NewReader(body))
		r.Header.Set("Origin", "http://"+address)
		r.Header.Set("X-Soseek-Admin", "1")
		r.Header.Set("Content-Type", "application/json")
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(path, res.Status)
		}
		return res
	}
	session := send("POST", "/admin/api/session", `{"token":"`+token+`"}`).Cookies()
	left := time.Now()
	send("GET", "/admin/api/session", "", session...)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a page that was closed keeps the service forever")
	}
	if away := time.Since(left); away < 6*idle {
		t.Fatalf("the page lost its service after %v", away)
	}
}

func TestDrainWaitsForAcceptedWork(t *testing.T) {
	drain := make(chan struct{})
	db, _, done := start(t, Options{Drain: drain})
	ctx := context.Background()
	p, _, err := db.CreatePrincipal(ctx, "p", 5_000_000, nil)
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := db.Submit(ctx, p, "drain-test-key", core.Request{Operation: "search", Query: "q", DeadlineSeconds: 60}, core.Plan{BudgetUSD: "0.10", Revision: "other"}, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	// Draining starts while the task is still queued; the worker has to pick it
	// up and record a final state before the service may leave.
	close(drain)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the service never stopped")
	}
	if got, err := db.GetRun(ctx, p.ID, run.ID); err != nil || !core.Terminal(got.Status) {
		t.Fatalf("stopped with an unfinished task: %s %v", got.Status, err)
	}
}
