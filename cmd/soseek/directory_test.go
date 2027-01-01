package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func plain(t *testing.T, source string, show func(*app, any)) string {
	t.Helper()
	var view any
	if err := json.Unmarshal([]byte(source), &view); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	show(&app{out: &out, err: &out}, view)
	return out.String()
}

func TestProvidersInPlainText(t *testing.T) {
	got := plain(t, `{"channels":[
		{"id":"a","provider":"exa","available":false,"unavailable_reason":"quota_cooling_down","declared_operations":["search","read"]},
		{"id":"b","provider":"exa","available":true,"declared_operations":["search","answer"]},
		{"id":"c","provider":"handbook","available":true,"about":"our team handbook","declared_operations":["search"]},
		{"id":"d","provider":"serper","available":false,"unavailable_reason":"quota_cooling_down","declared_operations":["search"]},
		{"id":"e","provider":"grok","available":true,"declared_operations":["planner"]}]}`, (*app).providersText)
	want := "exa       search, read, answer\nhandbook  search · our team handbook\nserper    search · not available now: quota cooling down\ngrok      research model\n\nOptions of one service: soseek operations NAME\n"
	if got != want {
		t.Fatal(got)
	}
	if got := plain(t, `{"channels":[]}`, (*app).providersText); !strings.Contains(got, "soseek setup") {
		t.Fatal(got)
	}
}

func TestOperationsInPlainText(t *testing.T) {
	got := plain(t, `{"operations":[
		{"id":"search","input_schema":{"properties":{"query":{"type":"string"},"type":{"enum":["auto","fast"]},"days":{"type":"integer","minimum":1,"maximum":30},
			"include":{"type":"array","items":{"type":"string"}},"contents":{"anyOf":[{"type":"boolean"},{"type":"object","properties":{"max":{"type":"integer"}}}]}},"required":["query"]}},
		{"id":"map"},{"id":"planner"}]}`,
		func(a *app, v any) { a.operationsText("exa", v) })
	want := "search: soseek search \"QUERY\" --provider exa --opt exa.NAME=VALUE\n  contents: true|false or {max: number}\n  days: 1 to 30\n  include: list of text\n  type: auto|fast\nAlso: map. See soseek operations exa.map\n"
	if got != want {
		t.Fatal(got)
	}
}

func TestOneOperationInPlainText(t *testing.T) {
	got := plain(t, `{"operations":[{"id":"map","input_schema":{"properties":{"url":{"type":"string"}},"required":["url"]}}]}`,
		func(a *app, v any) { a.operationsText("exa", v) })
	if got != "map: soseek call exa.map --input FILE\n  url (required): text\n" {
		t.Fatal(got)
	}
}

func TestUsageInPlainText(t *testing.T) {
	got := plain(t, `{"utc_day":"2027-01-01","reported_micros":413000,"estimated_micros":7050000,"reserved_micros":50000,"unsettled_attempts":1}`, (*app).usageText)
	for _, want := range []string{"$7.463 at most: $0.413 reported", "$7.05 estimated", "unconfirmed cost: 1, up to $0.05"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestACeilingIsNotCalledAnEstimate(t *testing.T) {
	of := func(estimated, ceiling int64) core.Result {
		u := core.Usage{EstimatedMicros: estimated}
		return core.Result{Usage: u, Attempts: []core.Attempt{{MaxMicros: ceiling, Usage: u}}}
	}
	if got := spent(of(8000, 16000)); got != "about $0.008" {
		t.Fatal(got)
	}
	if got := spent(of(50000, 50000)); got != "at most $0.05" {
		t.Fatal(got)
	}
	if got := spent(core.Result{Usage: core.Usage{UnsettledAttempts: 1, ReservedMicros: 1}}); got != "$0.00" {
		t.Fatal(got)
	}
	if got := spent(of(1, 1)); got != "$0.00" {
		t.Fatal(got)
	}
}
