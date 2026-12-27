package store

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

func TestForgetRemovesOnlyWhatOneServiceFound(t *testing.T) {
	ctx := context.Background()
	s := openTest(t)
	p := person(t, s, "alice", 1000)
	r := submit(t, s, p, "a question", 100)
	claim(t, s)
	for _, name := range []string{"brave", "exa"} {
		a, err := s.BeginAttempt(ctx, r.ID, core.Attempt{Provider: name, Channel: name + "-1", Operation: "search", MaxMicros: 10})
		if err != nil {
			t.Fatal(err)
		}
		a.Status, a.Usage = "succeeded", core.Usage{CostKnown: true, ReportedMicros: 5}
		if err = s.EndAttempt(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	found := func(names ...string) (o []core.Occurrence) {
		for _, n := range names {
			o = append(o, core.Occurrence{Provider: n, Channel: n + "-1", Rank: 1})
		}
		return
	}
	result := core.Result{Status: "succeeded", Answer: "Because. [S3]", Results: []core.Source{
		{ID: "S1", URL: "https://only.example/", Title: "secret-title", Snippet: "secret-1", FoundBy: []string{"brave"}, Occurrences: append(found("brave"), core.Occurrence{Provider: "brave"})},
		{ID: "S2", URL: "https://both.example/", Snippet: "secret-2", FoundBy: []string{"brave", "exa"}, Occurrences: found("brave", "exa")},
		{ID: "S3", URL: "https://cited.example/", Snippet: "secret-3", FoundBy: []string{"brave"}, Occurrences: found("brave")},
		{ID: "S4", URL: "https://exa.example/", Title: "kept", Snippet: "kept too", FoundBy: []string{"exa"}, Occurrences: found("exa")},
	}}
	if err := s.Checkpoint(ctx, r.ID, result); err != nil {
		t.Fatal(err)
	}
	if err := s.Finish(ctx, r.ID, result); err != nil {
		t.Fatal(err)
	}
	if done, err := s.Forget(ctx, []string{"brave-1"}, time.Hour); err != nil || len(done) != 0 {
		t.Fatalf("forgot a result that may still be fetched: %v %v", done, err)
	}
	if done, err := s.Forget(ctx, []string{"tavily-1"}, 0); err != nil || len(done) != 0 {
		t.Fatalf("forgot a task without that service: %v %v", done, err)
	}
	done, err := s.Forget(ctx, []string{"brave-1"}, 0)
	if err != nil || len(done) != 1 {
		t.Fatal(done, err)
	}
	run, err := s.GetRun(ctx, p.ID, r.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := run.Result
	urls := []string{}
	for _, src := range got.Results {
		urls = append(urls, src.URL)
	}
	if strings.Join(urls, " ") != "https://both.example/ https://cited.example/ https://exa.example/" || got.Results[2].Snippet != "kept too" || strings.Join(got.Results[0].FoundBy, ",") != "exa" {
		t.Fatalf("%+v", got.Results)
	}
	if got.Answer == "" || got.Usage.ReportedMicros != 10 || len(got.Warnings) != 1 {
		t.Fatalf("the answer, the cost, or the note is missing: %+v", got)
	}
	for _, file := range []string{s.path, s.path + "-wal"} {
		if raw, err := os.ReadFile(file); err != nil || bytes.Contains(raw, []byte("secret-")) {
			t.Fatal("content of the service is still readable in", filepath.Base(file), err)
		}
	}
	var left int
	if err = s.db.QueryRow(`SELECT count(*) FROM runs WHERE coalesce(result,'')||coalesce(checkpoint,'') LIKE '%secret%'`).Scan(&left); err != nil || left != 0 {
		t.Fatal("content of the service is still stored", err)
	}
	if done, err = s.Forget(ctx, []string{"brave-1"}, 0); err != nil || len(done) != 0 {
		t.Fatal("the same task was changed twice", done, err)
	}
}
