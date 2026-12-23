package engine

import (
	"context"
	"net"
	"strings"
	"testing"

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
	// Finishing before any search is questioned once and then accepted.
	if len(r.Attempts) != 2 || r.Attempts[0].Usage.EstimatedMicros != 3000 || r.StopReason != "goal_completed" {
		t.Fatalf("%s: %+v", r.StopReason, r.Attempts)
	}
}

func TestCutOffModelReplyIsNotACompletedPlan(t *testing.T) {
	e, _, up := fixture()
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return core.Completion{Message: core.Message{Role: "assistant"}, FinishReason: "length", Usage: core.Usage{CostKnown: true}}, nil
	}
	r := run(t, e, core.Request{Operation: "research", Query: "q"}, "r", "p")
	if r.Status != "failed" || r.StopReason != "planner_failed" || !strings.Contains(strings.Join(r.Warnings, " "), "max_output_tokens") {
		t.Fatalf("%s %s %v", r.Status, r.StopReason, r.Warnings)
	}
}

func TestCutOffAnswerIsKeptAndMarked(t *testing.T) {
	e, _, up := fixture()
	up.complete = func(context.Context, core.Channel, []core.Message, []core.Tool, int) (core.Completion, error) {
		return core.Completion{Message: core.Message{Role: "assistant", Content: "A long answer [S1]"}, FinishReason: "length", Usage: core.Usage{CostKnown: true}}, nil
	}
	r := run(t, e, core.Request{Operation: "answer", Mode: "pipeline", Query: "q"}, "r", "p")
	if r.Answer != "A long answer [S1]" || !strings.Contains(strings.Join(r.Warnings, " "), "cut off") {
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
