package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func textOf(result core.Result, o *options) (string, string) {
	var out, stderr bytes.Buffer
	a := &app{out: &out, err: &stderr}
	a.textResult(result, o)
	return out.String(), stderr.String()
}

func TestTextSearchIsMostlyEvidence(t *testing.T) {
	result := core.Result{RunID: "run_x", Status: "succeeded", Operation: "search", Queries: []core.EvidenceQuery{{Query: "zebra limit"}}, Warnings: []string{"bookkeeping note"}, Usage: core.Usage{ReportedMicros: 7000}}
	for i := 1; i <= 8; i++ {
		result.Results = append(result.Results, core.Source{ID: fmt.Sprintf("S%d", i), Title: "A title", URL: "https://example.org/page", Snippet: "...\n" + strings.Repeat("Unrelated words here. ", 40) + "\n...\nThe zebra limit is 42.\n..."})
	}
	out, stderr := textOf(result, &options{})
	if strings.Count(out, "zebra limit is 42") != excerptsShown || strings.Contains(out, "...") || !strings.Contains(out, "[S5]") || strings.Contains(out, "S6") {
		t.Fatal(out)
	}
	if stderr != "5 of 8 results · $0.007\n" {
		t.Fatal(stderr)
	}
	result.Queries[0].Query = "斑马"
	if out, _ = textOf(result, &options{}); strings.Count(out, "Unrelated words") < excerptsShown {
		t.Fatalf("results in another language lost their text: %s", out)
	}
	if out, _ = textOf(result, &options{limit: 8}); !strings.Contains(out, "[S8]") {
		t.Fatal("an explicit limit was ignored")
	}
}

func TestTextReadAnswersTheQuestionOrSaysSo(t *testing.T) {
	page := "# Guide\n\n" + strings.Repeat("Opening words about nothing special. ", 300) + "\n\n## Limits\n\nThe zebra limit is 42.\n\n## Zebra history\n\n" + strings.Repeat("Closing words. ", 100)
	result := core.Result{RunID: "run_x", Status: "succeeded", Operation: "read", Results: []core.Source{{ID: "S1", Title: "Guide", URL: "https://example.org/", Content: page}}}
	out, _ := textOf(result, &options{about: "zebra limit"})
	if !strings.Contains(out, "zebra limit is 42") || len(out) > 1500 || !strings.Contains(out, "Zebra history") {
		t.Fatalf("%d: %s", len(out), out)
	}
	out, stderr := textOf(result, &options{about: "submarine"})
	if !strings.Contains(stderr, "Nothing on this page matches") || !strings.Contains(out, "Opening words") {
		t.Fatal(stderr)
	}
	out, stderr = textOf(result, &options{})
	if len(out) > pageChars+500 || !strings.Contains(out, "Sections that follow: Limits") || !strings.Contains(stderr, "runs source run_x S1 --about") {
		t.Fatalf("%d %s", len(out), stderr)
	}
}

func TestTextSaysWhyResultsAreGone(t *testing.T) {
	note := "Results from brave were deleted because store_results is false. Search again only if needed. Charges may apply."
	_, stderr := textOf(core.Result{RunID: "run_x", Status: "succeeded", Operation: "search", Warnings: []string{"bookkeeping", note}, Forgotten: []string{"brave"}}, &options{})
	if !strings.Contains(stderr, note) || strings.Contains(stderr, "bookkeeping") {
		t.Fatal(stderr)
	}
}

func TestTextNamesServicesThatWereNotSearched(t *testing.T) {
	_, stderr := textOf(core.Result{Status: "succeeded", Operation: "search", OtherServices: []core.ServiceNote{{Provider: "handbook", About: "our team handbook"}}}, &options{})
	if !strings.Contains(stderr, "Also available: handbook (our team handbook). Use --provider handbook to search it.\n") {
		t.Fatal(stderr)
	}
}

func TestTextShowsWhatWentWrong(t *testing.T) {
	result := core.Result{RunID: "run_x", Status: "partial", Operation: "answer", Answer: "Yes [S2].", Gaps: []string{"no date found"},
		Results:  []core.Source{{ID: "S1", Title: "Unused", URL: "https://example.org/1"}, {ID: "S2", Title: "Used", URL: "https://example.org/2"}},
		Attempts: []core.Attempt{{Provider: "exa", Operation: "read", Error: core.E("upstream_timeout", "too slow")}},
		Usage:    core.Usage{EstimatedMicros: 20000, ReservedMicros: 10000, UnsettledAttempts: 1}}
	out, stderr := textOf(result, &options{})
	if out != "Yes [S2].\n\n[S2] Used https://example.org/2\n" {
		t.Fatalf("%q", out)
	}
	if free := spent(core.Result{Usage: core.Usage{EstimatedMicros: 1}}); free != "$0.00" {
		t.Fatal(free)
	}
	for _, want := range []string{"Not covered: no date found", "exa read failed: upstream_timeout", "partial · about $0.02, up to $0.01 more"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("missing %q in %s", want, stderr)
		}
	}
}

func TestTextNamesTheServicesBehindACombinedSearch(t *testing.T) {
	ok := func(name string) core.Attempt {
		return core.Attempt{Provider: name, Operation: "search", Status: "succeeded"}
	}
	result := core.Result{Status: "succeeded", Operation: "search", Attempts: []core.Attempt{ok("exa"), ok("tavily")}, Usage: core.Usage{ReportedMicros: 15000},
		Results: []core.Source{{ID: "S1", Title: "Both", URL: "https://example.org/1", FoundBy: []string{"exa", "tavily"}}, {ID: "S2", Title: "One", URL: "https://example.org/2", FoundBy: []string{"exa"}}}}
	out, stderr := textOf(result, &options{})
	if !strings.Contains(out, "[S1] Both · found by exa, tavily") || strings.Contains(out, "One ·") || stderr != "2 results from exa, tavily · $0.015\n" {
		t.Fatalf("%s%s", out, stderr)
	}
	alone := result
	alone.Attempts = result.Attempts[1:]
	if _, stderr = textOf(alone, &options{}); stderr != "2 results from tavily · $0.015\n" {
		t.Fatal("a single service is not named: ", stderr)
	}
	result.Attempts[0] = core.Attempt{Provider: "exa", Operation: "search", Status: "failed", Error: core.E("upstream_quota", "HTTP 402")}
	if _, stderr = textOf(result, &options{}); !strings.HasPrefix(stderr, "exa failed (upstream_quota); tavily answered instead\n") {
		t.Fatal(stderr)
	}
}

func TestAnswerNamesTheServicesItSearched(t *testing.T) {
	result := core.Result{Queries: []core.EvidenceQuery{{Query: "q", Providers: []string{"exa", "tavily", "firecrawl"}}}}
	for _, name := range []string{"exa", "tavily"} {
		result.Attempts = append(result.Attempts, core.Attempt{Provider: name, Operation: "search", Status: "succeeded"})
	}
	if got := searchedWith(result); got != "searched with exa, tavily (no answer from firecrawl) · " {
		t.Error(got)
	}
	result.Queries[0].Providers = []string{"exa"}
	if got := searchedWith(result); got != "" {
		t.Error("one service is not worth a line: " + got)
	}
}

func TestChineseTextAndAddressesStayShort(t *testing.T) {
	if got := fit(strings.Repeat("京", 50), 500); got != 250 {
		t.Fatal(got)
	}
	if got := fit("plain text", 500); got != 500 {
		t.Fatal(got)
	}
	for in, want := range map[string]string{
		"https://zh.wikipedia.org/wiki/%E4%BA%AC%E6%B2%AA?a=%20b": "https://zh.wikipedia.org/wiki/京沪?a=%20b",
		"https://example.org/%E2%80%AE%2F%FF":                     "https://example.org/%E2%80%AE%2F%FF", // no direction marks, no broken text
		"https://example.org/%E3%80%80":                           "https://example.org/%E3%80%80",
	} {
		if got := readableURL(in); got != want {
			t.Fatalf("%s: %s", in, got)
		}
	}
}
