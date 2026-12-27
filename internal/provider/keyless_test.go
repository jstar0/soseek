package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

const exaList = `Title: Write-Ahead Logging
URL: https://www.sqlite.org/wal.html
Published: 2026-08-25T00:00:00.000Z
Author: N/A
Highlights:
Checkpointing

...

By default, SQLite does a checkpoint automatically.

---

Title: Checkpoint a database
URL: https://sqlite.org/c3ref/wal_checkpoint_v2.html
Published: N/A
Author: N/A
Highlights:
## Checkpoint

---

not a new result`

const exaDocument = "# Write-Ahead Logging\nURL: https://www.sqlite.org/wal.html\nPublished: 2026-08-25\n\nThe default method.\n\n---\n\nMore."

func toolReply(text string, failed bool) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}, "isError": failed}})
	return "event: message\ndata: " + string(b) + "\n\n"
}

// keyless serves one reply and records what was asked.
func keyless(t *testing.T, name string, status int, kind, reply string) (core.Channel, func() (http.Header, string, map[string]any)) {
	t.Helper()
	var header http.Header
	var path string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header, path, body = r.Header.Clone(), r.URL.Path, decodeRequest(t, r)
		w.Header().Set("Content-Type", kind)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(server.Close)
	ch := core.Channel{ID: name, Provider: name, BaseURL: server.URL, Keyless: true, TimeoutSeconds: 2}
	return ch, func() (http.Header, string, map[string]any) { return header, path, body }
}

func TestKeylessSearchAndRead(t *testing.T) {
	cases := []struct {
		name, provider, path, kind, reply string
		call                              core.Call
		header, value                     string
		sources                           int
	}{
		{"exa search", "exa", "/mcp", "text/event-stream", toolReply(exaList, false), core.Call{Operation: "search", Query: "SQLite WAL", Limit: 2}, "Accept", "application/json, text/event-stream", 2},
		{"exa read", "exa", "/mcp", "text/event-stream", toolReply(exaDocument, false), core.Call{Operation: "read", URL: "https://www.sqlite.org/wal.html"}, "Accept", "application/json, text/event-stream", 1},
		{"tavily search", "tavily", "/search", "application/json", `{"results":[{"url":"https://go.dev/","content":"x"}]}`, core.Call{Operation: "search", Query: "Go"}, "X-Tavily-Access-Mode", "keyless", 1},
		{"tavily read", "tavily", "/extract", "application/json", `{"results":[{"url":"https://go.dev/","raw_content":"x"}]}`, core.Call{Operation: "read", URL: "https://go.dev/"}, "X-Tavily-Access-Mode", "keyless", 1},
		{"firecrawl search", "firecrawl", "/v2/search", "application/json", `{"success":true,"data":{"web":[{"url":"https://go.dev/","title":"Go"}]}}`, core.Call{Operation: "search", Query: "Go"}, "Content-Type", "application/json", 1},
		{"firecrawl read", "firecrawl", "/v2/scrape", "application/json", `{"success":true,"data":{"markdown":"x","metadata":{"sourceURL":"https://go.dev/"}}}`, core.Call{Operation: "read", URL: "https://go.dev/"}, "Content-Type", "application/json", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch, sent := keyless(t, tc.provider, 200, tc.kind, tc.reply)
			out, err := New().Call(context.Background(), ch, tc.call)
			if err != nil {
				t.Fatal(err)
			}
			header, path, _ := sent()
			if path != tc.path || header.Get(tc.header) != tc.value {
				t.Fatalf("%s %s=%q", path, tc.header, header.Get(tc.header))
			}
			for _, name := range []string{"Authorization", "X-Api-Key"} {
				if header.Get(name) != "" {
					t.Fatalf("a request without a key carries %s", name)
				}
			}
			if len(out.Sources) != tc.sources || !out.Usage.CostKnown || out.Usage.ReportedMicros != 0 {
				t.Fatalf("%+v", out)
			}
		})
	}
}

func TestKeylessExaTextBecomesSources(t *testing.T) {
	ch, sent := keyless(t, "exa", 200, "text/event-stream", toolReply(exaList, false))
	out, err := New().Call(context.Background(), ch, core.Call{Operation: "search", Query: "SQLite WAL", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	_, _, body := sent()
	if got := fmt.Sprint(body["method"], body["params"]); got != "tools/callmap[arguments:map[numResults:2 objective:SQLite WAL query:SQLite WAL] name:web_search_exa]" {
		t.Fatal(got)
	}
	first, second := out.Sources[0], out.Sources[1]
	if first.Title != "Write-Ahead Logging" || first.URL != "https://www.sqlite.org/wal.html" || first.PublishedAt != "2026-08-25T00:00:00.000Z" || first.Snippet != "Checkpointing\nBy default, SQLite does a checkpoint automatically." {
		t.Fatalf("%+v", first)
	}
	// A rule inside an excerpt does not start another result.
	if second.PublishedAt != "" || !strings.HasSuffix(second.Snippet, "not a new result") {
		t.Fatalf("%+v", second)
	}

	ch, _ = keyless(t, "exa", 200, "text/event-stream", toolReply(exaDocument, false))
	out, err = New().Call(context.Background(), ch, core.Call{Operation: "read", URL: "https://www.sqlite.org/wal.html"})
	if err != nil || out.Sources[0].Content != "The default method.\n\n---\n\nMore." || out.Sources[0].Title != "Write-Ahead Logging" || len(out.Warnings) != 0 {
		t.Fatalf("%+v %v", out, err)
	}
}

func TestKeylessExaReadsALongPageInParts(t *testing.T) {
	for _, total := range []int{3, 9} {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			arguments := object(object(decodeRequest(t, r)["params"])["arguments"])
			if got := num(arguments["offset"]); got != float64(calls*10) {
				t.Errorf("part %d starts at %v", calls, got)
			}
			text := fmt.Sprintf("# Long\nURL: https://go.dev/\n\npart%d wo", calls)
			if calls > 0 {
				text = fmt.Sprintf("# Long\nURL: https://go.dev/\n\nrd part%d wo", calls)
			}
			if calls++; calls < total {
				text += fmt.Sprintf("\n\n[Showing characters 0 to 9. Call web_fetch_exa with this URL and offset=%d to read more.]", calls*10)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, toolReply(text, false))
		}))
		out, err := New().Call(context.Background(), core.Channel{ID: "exa", Provider: "exa", BaseURL: server.URL, Keyless: true}, core.Call{Operation: "read", URL: "https://go.dev/"})
		server.Close()
		if err != nil || !strings.HasPrefix(out.Sources[0].Content, "part0 word part1 word part2 wo") || strings.Contains(out.Sources[0].Content, "Showing") {
			t.Fatalf("%+v %v", out, err)
		}
		if want := min(total, exaKeylessParts); calls != want || (len(out.Warnings) == 1) != (total > exaKeylessParts) {
			t.Fatalf("%d parts took %d calls: %v", total, calls, out.Warnings)
		}
	}
}

func TestKeylessRefusalsSendTheRequestElsewhere(t *testing.T) {
	cases := []struct {
		name, provider string
		status         int
		kind, reply    string
		code           string
	}{
		{"this network is not served", "firecrawl", 403, "application/json", `{"success":false,"error":"Unfortunately, your IP address looks like a VPN or proxy"}`, "upstream_forbidden"},
		{"daily use is spent", "firecrawl", 429, "application/json", `{}`, "upstream_rate_limited"},
		{"out of credits", "firecrawl", 402, "application/json", `{}`, "upstream_rate_limited"},
		{"too many requests", "tavily", 429, "application/json", `{"error":{"code":"ip_rate_limit_exceeded"}}`, "upstream_rate_limited"},
		{"too many requests, said in a result", "exa", 200, "text/event-stream", toolReply("You have hit the free rate limit.", true), "upstream_rate_limited"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch, _ := keyless(t, tc.provider, tc.status, tc.kind, tc.reply)
			_, err := New().Call(context.Background(), ch, core.Call{Operation: "search", Query: "Go"})
			var e *core.Error
			if !errors.As(err, &e) || e.Code != tc.code || e.Uncertain || e.RetryAfterSeconds != keylessWait {
				t.Fatalf("%+v", err)
			}
			// Advice about a wrong key would mislead somebody who has none.
			if strings.Contains(e.Message, "credential") {
				t.Fatal(e.Message)
			}
		})
	}
}

func TestOnePageThatIsRefusedSaysNothingAboutTheRest(t *testing.T) {
	ch, _ := keyless(t, "firecrawl", 403, "application/json", `{"success":false,"error":"This website is not supported"}`)
	_, err := New().Call(context.Background(), ch, core.Call{Operation: "read", URL: "https://example.com/"})
	var e *core.Error
	if !errors.As(err, &e) || e.Code != "upstream_forbidden" || e.RetryAfterSeconds != 0 || !strings.Contains(e.Message, "this page") {
		t.Fatalf("%+v", err)
	}
}

func TestUsedUpCreditIsNotAWrongKey(t *testing.T) {
	for _, tc := range []struct {
		provider, reply string
		status          int
		code            string
	}{
		{"tavily", `{"detail":{"error":"This request exceeds your plan's set usage limit."}}`, 432, "upstream_quota"},
		{"tavily", `{"detail":{"error":"This request exceeds the pay-as-you-go limit."}}`, 433, "upstream_quota"},
		{"serper", `{"message":"Not enough credits","statusCode":400}`, 400, "upstream_quota"},
		{"serper", `{"message":"Missing query parameter","statusCode":400}`, 400, "upstream_invalid_request"},
	} {
		ch, _ := keyless(t, tc.provider, tc.status, "application/json", tc.reply)
		ch.Keyless, ch.KeyFile = false, "key"
		_, err := NewWithKeyResolver(func(core.Channel) (string, error) { return "k", nil }).Call(context.Background(), ch, core.Call{Operation: "search", Query: "Go"})
		var e *core.Error
		if !errors.As(err, &e) || e.Code != tc.code {
			t.Fatalf("%s %d: %+v", tc.provider, tc.status, err)
		}
	}
}

func TestKeylessKeepsTheWaitTheServiceNamed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
	}))
	defer server.Close()
	_, err := New().Call(context.Background(), core.Channel{ID: "tavily", Provider: "tavily", BaseURL: server.URL, Keyless: true}, core.Call{Operation: "search", Query: "Go"})
	var e *core.Error
	if !errors.As(err, &e) || e.RetryAfterSeconds != 60 {
		t.Fatalf("%+v", err)
	}
}

func TestKeylessExaSaysWhichOptionsNeedAKey(t *testing.T) {
	ch := core.Channel{ID: "exa", Provider: "exa", BaseURL: "https://mcp.exa.ai", Keyless: true}
	for _, call := range []core.Call{
		{Operation: "search", Query: "Go", Options: map[string]any{"exa.category": "news"}},
		{Operation: "answer", Query: "Go"},
	} {
		if err := New().Validate(ch, call); err == nil || !strings.Contains(err.Error(), "needs an Exa API key") {
			t.Fatalf("%+v: %v", call, err)
		}
	}
	call := StandardSearchCall(ch, core.Call{Operation: "search", Query: "Go", Limit: 5})
	if err := New().Validate(ch, call); err != nil {
		t.Fatal(err)
	}
}

func TestKeylessAnswersThatMakeNoSense(t *testing.T) {
	ch, _ := keyless(t, "exa", 200, "text/event-stream", toolReply("No search results found. Please try a different query.", false))
	if out, err := New().Call(context.Background(), ch, core.Call{Operation: "search", Query: "Go"}); err != nil || len(out.Sources) != 0 {
		t.Fatalf("nothing found is not an error: %+v %v", out, err)
	}
	for _, reply := range []string{"", "event: message\ndata: {}\n\n", toolReply("1. Go <https://go.dev/>\nNo results are hidden.", false), `data: {"jsonrpc":"2.0","id":1,"result":{"content":[]}}` + "\n\n"} {
		ch, _ := keyless(t, "exa", 200, "text/event-stream", reply)
		if out, err := New().Call(context.Background(), ch, core.Call{Operation: "search", Query: "Go"}); err == nil {
			t.Fatalf("%q was accepted: %+v", reply, out)
		}
	}
	ch, _ = keyless(t, "exa", 200, "text/event-stream", toolReply("Error fetching URL(s): https://example.invalid/none: CRAWL_NETWORK_ERROR", true))
	_, err := New().Call(context.Background(), ch, core.Call{Operation: "read", URL: "https://example.invalid/none"})
	var e *core.Error
	if !errors.As(err, &e) || e.Code != "upstream_operation_failed" {
		t.Fatalf("%+v", err)
	}
}
