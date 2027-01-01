package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

func TestResearchUsesAnyConfiguredModel(t *testing.T) {
	e, _, up := fixture()
	for i := range e.cfg.Channels {
		if e.cfg.Channels[i].ID == "grok" {
			e.cfg.Channels[i].Provider = "openai"
			e.cfg.Channels[i].Operations = []string{"planner"}
			e.cfg.Channels[i].Prices = &core.Prices{InputPerMillion: 2, OutputPerMillion: 10}
			e.cfg.Channels[i].MaxOutputTokens = 9000
		}
	}
	up.complete = func(_ context.Context, ch core.Channel, m []core.Message, tools []core.Tool, limit int) (core.Completion, error) {
		if ch.Provider != "openai" || limit != 9000 {
			t.Errorf("channel %s limit %d", ch.Provider, limit)
		}
		if strings.Contains(strings.ToLower(m[0].Content.(string)), "grok") {
			t.Error("the prompt offers a provider that is not configured")
		}
		out := core.Completion{Message: core.Message{Role: "assistant", ToolCalls: []core.ToolCall{{ID: "f", Type: "function", Function: core.ToolFunction{Name: "finish", Arguments: `{"summary":"s","gaps":[]}`}}}}, Usage: core.Usage{InputTokens: 1000, OutputTokens: 100}}
		return out, nil
	}
	r := run(t, e, core.Request{Operation: "research", Query: "q"}, "r", "p")
	// The goal is searched first, so one round with the model can be enough.
	if len(r.Attempts) != 2 || r.Attempts[0].Operation != "search" || r.Attempts[1].Usage.EstimatedMicros != 3000 || r.StopReason != "goal_completed" {
		t.Fatalf("%s: %+v", r.StopReason, r.Attempts)
	}
}

func TestCutOffModelReplyIsNotACompletedPlan(t *testing.T) {
	e, _, up := fixture()
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return core.Completion{Message: core.Message{Role: "assistant"}, FinishReason: "length", Usage: core.Usage{CostKnown: true}}, nil
	}
	r := run(t, e, core.Request{Operation: "research", Query: "q"}, "r", "p")
	if r.Status != "partial" || r.StopReason != "planner_failed" || !strings.Contains(strings.Join(r.Warnings, " "), "max_output_tokens") {
		t.Fatalf("%s %s %v", r.Status, r.StopReason, r.Warnings)
	}
}

func TestCutOffAnswerIsKeptAndMarked(t *testing.T) {
	e, _, up := fixture()
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return core.Completion{Message: core.Message{Role: "assistant", Content: "A long answer [S1]"}, FinishReason: "length", Usage: core.Usage{CostKnown: true}}, nil
	}
	r := run(t, e, core.Request{Operation: "answer", Mode: "pipeline", Query: "q"}, "r", "p")
	if r.Answer != "A long answer [S1]" || r.Status != "partial" || !strings.Contains(strings.Join(r.Gaps, " "), "cut off") {
		t.Fatalf("%q %v", r.Answer, r.Warnings)
	}
}

func TestFixedPlanReservesItsOwnCeiling(t *testing.T) {
	e, _, _ := fixture()
	p := core.Principal{ID: "p"}
	plan, err := e.Plan(core.Request{Operation: "search", Query: "q"}, p)
	if err != nil || plan.BudgetUSD != "0.002000" || plan.Request.BudgetUSD != plan.BudgetUSD {
		t.Fatalf("search and its one fallback cost at most 0.002: %+v %v", plan, err)
	}
	if plan, _ = e.Plan(core.Request{Operation: "search", Query: "q", BudgetUSD: "0.05"}, p); plan.BudgetUSD != "0.050000" {
		t.Fatalf("explicit budget changed: %s", plan.BudgetUSD)
	}
	if plan, _ = e.Plan(core.Request{Operation: "research", Query: "q"}, p); plan.BudgetUSD != "0.100000" {
		t.Fatalf("research budget changed: %s", plan.BudgetUSD)
	}
}

func TestPlaceholderDNSOnlyPassesForNamedRemoteReads(t *testing.T) {
	e, _, _ := fixture()
	answer := "198.18.11.175"
	e.resolve = func(_ context.Context, host string) ([]net.IPAddr, error) {
		if ip := net.ParseIP(host); ip != nil {
			return []net.IPAddr{{IP: ip}}, nil
		}
		return []net.IPAddr{{IP: net.ParseIP(answer)}}, nil
	}
	check := func(raw string, remote bool) error {
		return e.validateTargets(context.Background(), core.Call{URL: raw}, remote)
	}
	if err := check("https://go.dev/doc/", true); err != nil {
		t.Fatalf("a proxy placeholder blocked a public page: %v", err)
	}
	for name, err := range map[string]error{
		"reader on this computer": check("https://go.dev/doc/", false),
		"literal placeholder":     check("http://198.18.0.1/", true),
		"literal private":         check("http://192.168.1.1/", true),
		"localhost":               check("http://localhost/", true),
	} {
		if err == nil {
			t.Errorf("%s was allowed", name)
		}
	}
	answer = "10.0.0.5"
	if check("https://internal.example/", true) == nil {
		t.Error("a name on the private network was allowed")
	}
	for base, public := range map[string]bool{"https://api.exa.ai": true, "https://r.jina.ai": true, "http://127.0.0.1:3002": false, "https://10.0.0.5": false, "https://reader.corp.example": false, "": false} {
		if publicReader(core.Channel{BaseURL: base}) != public {
			t.Errorf("reader %q misjudged", base)
		}
	}
}

func finishWith(answer string) core.Completion {
	b, _ := json.Marshal(map[string]any{"summary": "", "gaps": []string{}, "answer": answer})
	return tool("finish", string(b), "f")
}

func TestAnswerIsWrittenInTheFinishingRound(t *testing.T) {
	for name, tc := range map[string]struct {
		answer string
		rounds int
	}{"checked": {"Yes [S1].", 1}, "invented source": {"Yes [S99].", 2}, "no source": {"Yes.", 2}} {
		e, db, up := fixture()
		rounds := 0
		up.complete = func(_ context.Context, _ core.Channel, m []core.Message, tools []core.Tool, _ int) (core.Completion, error) {
			if len(db.checkpoints) == 0 || len(db.checkpoints[0].Results) == 0 {
				t.Error("people cannot see what the first search found while the model works")
			}
			if rounds++; len(tools) == 0 {
				return core.Completion{Message: core.Message{Content: "Written separately [S1]."}, Usage: core.Usage{CostKnown: true}}, nil
			}
			if b, _ := json.Marshal(m); !strings.Contains(string(b), "original evidence") {
				t.Error("the first round does not see the first search")
			}
			return finishWith(tc.answer), nil
		}
		r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
		if rounds != tc.rounds || r.Status != "succeeded" || !strings.Contains(r.Answer, "[S1]") || strings.Contains(r.Answer, "S99") {
			t.Errorf("%s: rounds=%d %s %q", name, rounds, r.Status, r.Answer)
		}
	}
}

func TestFirstSearchLeavesRoomForTheModel(t *testing.T) {
	e, db, up := fixture()
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return tool("search", `{"query":"q"}`, "a"), nil
	}
	run(t, e, core.Request{Operation: "answer", Query: "q", BudgetUSD: "0.0105"}, "r", "p") // two model calls cost up to 0.01
	if db.attempts[0].Operation != "planner" {
		t.Fatalf("a tight budget was spent on %s first", db.attempts[0].Operation)
	}
}

func TestReadShowsWhatWasAskedForAndIsNotPaidTwice(t *testing.T) {
	e, _, up := fixture()
	page := strings.Repeat("General introduction without details. ", 300) + "\n\n## Limits\n\nThe zebra limit is 42.\n\n" + strings.Repeat("Closing remarks. ", 300) + "\n\nThe giraffe limit is 7.\n"
	reads, rounds := 0, 0
	up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
		source := core.Source{URL: "https://example.org/page", Snippet: "a page"}
		if c.Operation == "read" {
			reads++
			source.Content = page
		}
		return core.Output{Sources: []core.Source{source}, Usage: core.Usage{CostKnown: true}}, nil
	}
	up.complete = func(_ context.Context, _ core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		last := ""
		for _, message := range m {
			if message.Role == "tool" {
				last = message.Content.(string)
			}
		}
		switch rounds++; rounds {
		case 1:
			return tool("read", `{"url":"https://example.org/page","about":"zebra limit"}`, "a"), nil
		case 2:
			if !strings.Contains(last, "zebra limit is 42") || len(last) > 5000 {
				t.Errorf("the asked passage is missing or buried in %d bytes", len(last))
			}
			return tool("read", `{"url":"https://example.org/page","about":"giraffe limit"}`, "b"), nil
		}
		if !strings.Contains(last, "giraffe limit is 7") {
			t.Error("a second question about the page went unanswered")
		}
		return finishWith("42 and 7 [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if reads != 1 || r.Status != "succeeded" {
		t.Fatalf("reads=%d status=%s %v", reads, r.Status, r.Warnings)
	}
}

func TestResearchContinuesWithAnotherModel(t *testing.T) {
	e, _, up := fixture()
	backup := e.cfg.Channels[3]
	backup.ID, backup.QuotaGroup = "backup", "backup"
	e.cfg.Channels = append(e.cfg.Channels, backup)
	e.cfg.PlannerFallbacks = []string{"backup"}
	asked := []string{}
	up.complete = func(_ context.Context, c core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		asked = append(asked, c.ID)
		if c.ID == "grok" {
			return core.Completion{}, &core.Error{Code: "upstream_error", Message: "upstream returned HTTP 503", Uncertain: true}
		}
		return finishWith("Yes [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if r.Answer == "" || strings.Join(asked, ",") != "grok,backup" || !strings.Contains(strings.Join(r.Warnings, " "), "continued with backup") {
		t.Fatalf("%v %s %v", asked, r.Status, r.Warnings)
	}
	// The next task does not wait for the failed one again.
	asked = nil
	run(t, e, core.Request{Operation: "answer", Query: "q2"}, "r2", "p")
	if strings.Join(asked, ",") != "backup" {
		t.Fatalf("asked %v", asked)
	}
	// Limits that hold for any model do not cause a switch.
	if modelReplaceable(core.E("budget_exhausted", "")) || modelReplaceable(core.E("model_context_limit", "")) {
		t.Fatal("switching models cannot help here")
	}
}

func TestReportedCreditsReplaceTheCeiling(t *testing.T) {
	for credits, want := range map[float64]int64{2: 1000, 0: 0} {
		e, db, up := fixture()
		for i := range e.cfg.Channels {
			e.cfg.Channels[i].Prices = &core.Prices{Credit: 0.0005}
		}
		up.call = func(context.Context, core.Channel, core.Call) (core.Output, error) {
			return core.Output{Sources: []core.Source{{URL: "https://example.org/"}}, Usage: core.Usage{Credits: credits, CreditsKnown: true, UnsettledAttempts: 1}}, nil
		}
		run(t, e, core.Request{Operation: "search", Query: "q", Provider: "exa"}, "r", "p")
		if u := db.attempts[0].Usage; u.EstimatedMicros != want || u.CostKnown != (want == 0) {
			t.Fatalf("%v credits: %+v", credits, u)
		}
	}
}

func TestOneRoundReadsPagesTogether(t *testing.T) {
	e, _, up := fixture()
	var running, most atomic.Int32
	up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
		if c.Operation == "read" {
			now := running.Add(1)
			for {
				if old := most.Load(); now <= old || most.CompareAndSwap(old, now) {
					break
				}
			}
			time.Sleep(60 * time.Millisecond)
			running.Add(-1)
			if strings.HasSuffix(c.URL, "/2") {
				return core.Output{}, core.E("upstream_invalid_request", "no such page")
			}
			return core.Output{Sources: []core.Source{{URL: c.URL, Content: "text of " + c.URL}}, Usage: core.Usage{CostKnown: true}}, nil
		}
		return core.Output{Sources: []core.Source{{URL: "https://example.org/found", Snippet: "s"}}, Usage: core.Usage{CostKnown: true}}, nil
	}
	rounds := 0
	up.complete = func(_ context.Context, _ core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		if rounds++; rounds == 1 {
			out := core.Completion{Message: core.Message{Role: "assistant"}, Usage: core.Usage{CostKnown: true}}
			for i := 1; i <= 3; i++ {
				out.Message.ToolCalls = append(out.Message.ToolCalls, tool("read", fmt.Sprintf(`{"url":"https://example.org/%d"}`, i), fmt.Sprint("t", i)).Message.ToolCalls...)
			}
			return out, nil
		}
		order := []string{}
		for _, message := range m {
			if message.Role != "tool" {
				continue
			}
			order = append(order, message.ToolCallID)
			var said struct {
				Status   string   `json:"status"`
				Attempts []string `json:"attempt_ids"`
			}
			_ = json.Unmarshal([]byte(message.Content.(string)), &said)
			want := map[bool]string{true: "failed", false: "succeeded"}[message.ToolCallID == "t2"]
			if said.Status != want || len(said.Attempts) != 1 {
				t.Errorf("%s was told %s with attempts %v", message.ToolCallID, said.Status, said.Attempts)
			}
		}
		if strings.Join(order, " ") != "t1 t2 t3" {
			t.Errorf("results arrived as %v", order)
		}
		return finishWith("Done [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if most.Load() < 2 || r.Answer == "" {
		t.Fatalf("at most %d pages at a time, answer %q", most.Load(), r.Answer)
	}
}

func TestFailedModelIsNotAskedToWriteTheAnswer(t *testing.T) {
	e, _, up := fixture()
	asked := 0
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		asked++
		return core.Completion{}, &core.Error{Code: "upstream_error", Message: "upstream returned HTTP 503", Uncertain: true}
	}
	if r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p"); asked != 1 || r.Status != "partial" || len(r.Results) == 0 {
		t.Fatalf("asked %d times, %s with %d results", asked, r.Status, len(r.Results))
	}
}

// A long page must not leave the pages read after it empty.
func TestLongPagesLeaveRoomForOthers(t *testing.T) {
	e, _, up := fixture()
	filler := strings.Repeat("Unrelated prose about gardening and weather. ", 1000) // 45 kB
	up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
		source := core.Source{URL: "https://example.org/found", Snippet: "s"}
		if c.Operation == "read" {
			source = core.Source{URL: c.URL, Content: filler + "\n\n## Limits\n\nThe zebra limit on " + c.URL + " is 42.\n\n" + filler}
		}
		return core.Output{Sources: []core.Source{source}, Usage: core.Usage{CostKnown: true}}, nil
	}
	rounds := 0
	up.complete = func(_ context.Context, _ core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		if rounds++; rounds > 1 {
			return finishWith("42 [S1]."), nil
		}
		out := core.Completion{Message: core.Message{Role: "assistant"}, Usage: core.Usage{CostKnown: true}}
		for i := 1; i <= 6; i++ {
			out.Message.ToolCalls = append(out.Message.ToolCalls, tool("read", fmt.Sprintf(`{"url":"https://example.org/%d","about":"zebra limit"}`, i), fmt.Sprint("t", i)).Message.ToolCalls...)
		}
		return out, nil
	}
	s := &execution{e: e, sourceIDs: map[string]string{}, run: core.Run{ID: "r", Principal: core.Principal{ID: "p"}, Request: core.Request{Operation: "answer", Query: "zebra limit"}, BudgetMicros: 100000}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.agent(ctx)
	pages := 0
	for _, source := range s.sources {
		if source.Content == "" {
			continue
		}
		pages++
		if len(source.Content) != 60000 || !source.Truncated {
			t.Errorf("%s kept %d bytes", source.URL, len(source.Content))
		}
		if _, err := s.inspect(inspectArgs{SourceID: source.ID, Query: "zebra limit", MaxChars: 200}); err != nil {
			t.Errorf("%s: %v", source.URL, err)
		}
	}
	if pages != 6 {
		t.Fatalf("%d pages with text", pages)
	}
	// Text from search results still has one common limit.
	for i := range 3 {
		s.ingest(core.Output{Sources: []core.Source{{URL: fmt.Sprintf("https://example.com/%d", i), Content: filler}}}, e.cfg.Channels[0], "search")
	}
	if common := s.chars - s.pageChars; common != 60000 {
		t.Fatalf("search results kept %d bytes", common)
	}
}

func TestInspectionWorksOnceThePageWasRead(t *testing.T) {
	e, _, up := fixture()
	up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
		source := core.Source{URL: "https://example.org/page", Snippet: "s"}
		if c.Operation == "read" {
			source.Content = "The zebra limit is 42."
		}
		return core.Output{Sources: []core.Source{source}, Usage: core.Usage{CostKnown: true}}, nil
	}
	rounds, last := 0, ""
	up.complete = func(_ context.Context, _ core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		for _, message := range m {
			if message.Role == "tool" {
				last = message.Content.(string)
			}
		}
		switch rounds++; rounds {
		case 1, 3:
			return tool("inspect", `{"source_id":"S1","query":"zebra"}`, fmt.Sprint("i", rounds)), nil
		case 2:
			if !strings.Contains(last, "evidence_not_read") {
				t.Errorf("an unread page was inspected: %s", last)
			}
			return tool("read", `{"url":"https://example.org/page"}`, "r"), nil
		}
		return finishWith("42 [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if r.Answer == "" || !strings.Contains(last, "limit is 42") {
		t.Fatalf("%s, inspected: %s", r.StopReason, last)
	}
	if r.Status != "succeeded" || strings.Contains(strings.Join(r.Warnings, " "), "evidence_not_read") {
		t.Errorf("a mistake the model corrected made the answer %s: %v", r.Status, r.Warnings)
	}
}

// Models behind one gateway go away together for a few seconds.
func TestModelsRefusedTogetherAreAskedAgain(t *testing.T) {
	previous := modelWaits
	modelWaits = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { modelWaits = previous })
	for _, tc := range []struct {
		name          string
		down, status  int
		wantAsked     string
		wantCompleted bool
	}{
		{"back after a moment", 3, 502, "grok,backup,backup,backup", true},
		{"stays away", 99, 503, "grok,backup,backup,backup", false},
		{"may have been charged", 99, 500, "grok,backup", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _, up := fixture()
			backup := e.cfg.Channels[3]
			backup.ID, backup.QuotaGroup = "backup", "backup"
			e.cfg.Channels = append(e.cfg.Channels, backup)
			e.cfg.PlannerFallbacks = []string{"backup"}
			asked := []string{}
			up.complete = func(_ context.Context, c core.Channel, _ []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
				asked = append(asked, c.ID)
				if len(asked) <= tc.down {
					return core.Completion{}, &core.Error{Code: "upstream_error", Message: "refused", HTTPStatus: tc.status, Uncertain: true}
				}
				return finishWith("Yes [S1]."), nil
			}
			r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
			if strings.Join(asked, ",") != tc.wantAsked || (r.Answer != "") != tc.wantCompleted {
				t.Fatalf("asked %v, answer %q, %v", asked, r.Answer, r.Warnings)
			}
		})
	}
}

// The service says when it takes requests again. The research waits for that
// instead of ending without an answer, unless too little time would be left.
func TestLastModelWaitsForItsRateLimit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		retryAfter int
		wantAsked  string
	}{
		{"soon", 1, "grok,backup,backup"},
		{"after the deadline", 30, "grok,backup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _, up := fixture()
			backup := e.cfg.Channels[3]
			backup.ID = "backup" // in the same quota group
			e.cfg.Channels = append(e.cfg.Channels, backup)
			e.cfg.PlannerFallbacks = []string{"backup"}
			asked := []string{}
			up.complete = func(_ context.Context, c core.Channel, _ []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
				switch asked = append(asked, c.ID); len(asked) {
				case 1:
					return core.Completion{}, &core.Error{Code: "upstream_error", Message: "refused", HTTPStatus: 502, Uncertain: true}
				case 2:
					return core.Completion{}, &core.Error{Code: "upstream_rate_limited", Message: "slow down", HTTPStatus: 429, Retryable: true, RetryAfterSeconds: tc.retryAfter}
				}
				return finishWith("Yes [S1]."), nil
			}
			started := time.Now()
			r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
			if strings.Join(asked, ",") != tc.wantAsked || (r.Answer != "") != (tc.retryAfter == 1) {
				t.Fatalf("asked %v, answer %q, %v", asked, r.Answer, r.Warnings)
			}
			if tc.retryAfter > 1 && time.Since(started) > time.Second {
				t.Fatal("waited for a model that could not be asked in time")
			}
		})
	}
}

// Requests that a gateway could not pass on cost nothing and must not use up the
// budget that the answer needs. Other failures may have been charged.
func TestRefusedRequestsLeaveBudgetForTheAnswer(t *testing.T) {
	previous := modelWaits
	modelWaits = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { modelWaits = previous })
	e, _, up := fixture()
	e.cfg.Channels[3].CostBounds["planner"] = 40000 // of 100000
	asked := 0
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		if asked++; asked <= 2 {
			return core.Completion{}, &core.Error{Code: "upstream_error", Message: "refused", HTTPStatus: 502, Uncertain: true}
		}
		return finishWith("Yes [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if r.Answer == "" || r.Usage.ReservedMicros != 0 || r.Usage.UnsettledAttempts != 0 {
		t.Fatalf("answer %q, %+v, %v", r.Answer, r.Usage, r.Warnings)
	}
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return core.Completion{}, &core.Error{Code: "upstream_error", Message: "broke", HTTPStatus: 500, Uncertain: true}
	}
	if r = run(t, e, core.Request{Operation: "answer", Query: "q"}, "r2", "p"); r.Usage.ReservedMicros != 40000 {
		t.Fatalf("a failure that may have been charged was not kept: %+v", r.Usage)
	}
}

func TestTooManyCallsInOneRound(t *testing.T) {
	e, _, up := fixture()
	searches := atomic.Int32{}
	up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
		searches.Add(1)
		return core.Output{Sources: []core.Source{{URL: "https://example.org/" + url.PathEscape(c.Query), Snippet: "s"}}, Usage: core.Usage{CostKnown: true}}, nil
	}
	rounds, refused := 0, 0
	up.complete = func(_ context.Context, _ core.Channel, m []core.Message, _ []core.Tool, _ int) (core.Completion, error) {
		if rounds++; rounds == 1 {
			many := core.Completion{Usage: core.Usage{CostKnown: true}}
			for i := range roundCalls + 3 {
				many.Message.ToolCalls = append(many.Message.ToolCalls, tool("search", fmt.Sprintf(`{"query":"part %d"}`, i), fmt.Sprint("c", i)).Message.ToolCalls...)
			}
			return many, nil
		}
		replies := 0
		for _, message := range m {
			if message.Role == "tool" && strings.HasPrefix(message.ToolCallID, "c") {
				replies++
				if strings.Contains(message.Content.(string), "too_many_calls") {
					refused++
				}
			}
		}
		if replies != roundCalls+3 {
			t.Errorf("%d of %d calls got a reply", replies, roundCalls+3)
		}
		return finishWith("Done [S1]."), nil
	}
	r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
	if r.Status != "succeeded" || refused != 3 || searches.Load() != roundCalls+1 { // and the search before the first round
		t.Fatalf("%s %s: %d refused, %d searches, %v", r.Status, r.StopReason, refused, searches.Load(), r.Warnings)
	}
}

func TestAnswerIsCompleteWithoutAPageThatFailed(t *testing.T) {
	for _, gap := range []string{"", "the second part"} {
		e, _, up := fixture()
		up.call = func(_ context.Context, _ core.Channel, c core.Call) (core.Output, error) {
			if c.Operation == "read" {
				return core.Output{}, core.E("upstream_error", "upstream returned HTTP 500")
			}
			return core.Output{Sources: []core.Source{{URL: "https://example.org/page", Snippet: "42"}}, Usage: core.Usage{CostKnown: true}}, nil
		}
		rounds := 0
		up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
			if rounds++; rounds == 1 {
				return tool("read", `{"url":"https://example.org/page"}`, "r"), nil
			}
			if gap != "" {
				return tool("finish", `{"answer":"42 [S1].","gaps":["`+gap+`"]}`, "f"), nil
			}
			return finishWith("42 [S1]."), nil
		}
		r := run(t, e, core.Request{Operation: "answer", Query: "q"}, "r", "p")
		if want := map[bool]string{true: "succeeded", false: "partial"}[gap == ""]; r.Status != want || r.Answer == "" {
			t.Errorf("gap %q: %s, want %s (%s, %v)", gap, r.Status, want, r.StopReason, r.Warnings)
		}
	}
}
