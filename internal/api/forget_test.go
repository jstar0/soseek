package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/engine"
	"github.com/jstar0/soseek/internal/store"
)

// Brave's terms allow only transient storage, so nothing it found is cached,
// and nothing is left when the service has stopped.
func TestNothingBraveFoundIsLeftBehind(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	db, err := store.Open(filepath.Join(t.TempDir(), "private", "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, _, err := db.CreatePrincipal(ctx, "User", 5_000_000, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := core.Config{Revision: "test", ArtifactDir: t.TempDir(), SearchOrder: []string{"brave"}, Channels: []core.Channel{{ID: "brave", Provider: "brave", BaseURL: "https://api.example.org/v1", Operations: []string{"search"}, CostBounds: map[string]int64{"search": 5000}, RPM: 1000, HTTP: &core.HTTPAdapter{Search: &core.HTTPOperation{Path: "s", Input: "q", Results: "r"}}}}}
	config.Defaults(&cfg)
	up := &testUpstream{}
	e := engine.New(cfg, db, up)
	s := New(cfg, db, e)
	s.Start(ctx)
	var id string
	for _, key := range []string{"first", "second"} { // the same question twice
		req := core.Request{Operation: "search", Query: "a question"}
		plan, err := e.Plan(req, p)
		if err != nil {
			t.Fatal(err)
		}
		run, _, err := db.Submit(ctx, p, key, plan.Request, plan, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; !core.Terminal(run.Status) && i < 500; i++ {
			time.Sleep(10 * time.Millisecond)
			if run, err = db.GetRun(ctx, p.ID, run.ID); err != nil {
				t.Fatal(err)
			}
		}
		if len(run.Result.Results) == 0 || run.Result.Attempts[0].Cached {
			t.Fatalf("the result was not delivered, or came from a cache: %+v", run.Result)
		}
		id = run.ID
	}
	cancel()
	s.Wait()
	run, err := db.GetRun(context.Background(), p.ID, id)
	if err != nil || len(run.Result.Results) != 0 || len(run.Result.Warnings) == 0 {
		t.Fatalf("results are left after the service stopped: %+v %v", run.Result, err)
	}
	b, err := os.ReadFile(filepath.Join(cfg.ArtifactDir, id+".json"))
	if err != nil || strings.Contains(string(b), `"snippet"`) || !strings.Contains(string(b), `"forgotten"`) {
		t.Fatalf("the exported file still has them: %s %v", b, err)
	}
}
