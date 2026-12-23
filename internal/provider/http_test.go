package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func declaredSearch(base string) core.Channel {
	return core.Channel{ID: "mine", Provider: "mine", BaseURL: base, KeyEnv: "SOSEEK_PROVIDER_TEST_KEY", TimeoutSeconds: 2, Operations: []string{"search"}, HTTP: &core.HTTPAdapter{
		Auth:   "X-Token: {key}",
		Search: &core.HTTPOperation{Path: "web/search", Input: "q", Limit: "count", MaxLimit: 20, Params: map[string]any{"country": "US", "strict": false, "size": float64(1000000)}, Results: "web.results", Fields: core.HTTPFields{URL: "url", Title: "title", Snippet: "description", Published: "meta.age"}},
	}}
}

func TestDeclaredSearchNeedsNoAdapterCode(t *testing.T) {
	t.Setenv("SOSEEK_PROVIDER_TEST_KEY", fixtureKey)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/v1/web/search" || r.Header.Get("X-Token") != fixtureKey || r.Header.Get("Authorization") != "" {
			t.Errorf("request: %s %s %v", r.Method, r.URL.Path, r.Header)
		}
		if q.Get("q") != "go & rust" || q.Get("count") != "20" || q.Get("country") != "DE" || q.Get("strict") != "false" || q.Get("size") != "1000000" {
			t.Errorf("query: %v", q)
		}
		_, _ = io.WriteString(w, `{"web":{"results":[{"url":"https://a.example/","title":"A","description":"first","meta":{"age":"2026-01-01"}},{"title":"no address"},{"url":"https://b.example/","title":"B"}]}}`)
	}))
	defer server.Close()
	ch := declaredSearch(server.URL + "/v1")
	if err := ValidateHTTP(ch); err != nil {
		t.Fatal(err)
	}
	client := New().WithChannels([]core.Channel{ch})
	out, err := client.Call(context.Background(), ch, core.Call{Operation: "search", Query: "go & rust", Limit: 40, Options: map[string]any{"country": "DE"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Sources) != 2 || out.Sources[0].Snippet != "first" || out.Sources[0].PublishedAt != "2026-01-01" || out.Sources[1].Occurrences[0].Rank != 2 || out.Sources[0].FoundBy[0] != "mine" {
		t.Fatalf("sources: %+v", out.Sources)
	}
	for name, options := range map[string]map[string]any{"unknown": {"api_base": "x"}, "wrong type": {"strict": "yes"}} {
		if err := client.Validate(ch, core.Call{Operation: "search", Query: "q", Options: options}); err == nil {
			t.Fatalf("%s option accepted", name)
		}
	}
	ops := client.Operations("mine")
	if len(ops) != 1 || ops[0].ID != "search" || object(ops[0].Schema["properties"])["country"] == nil {
		t.Fatalf("discovery: %+v", ops)
	}
}

func TestDeclaredReadWithoutKey(t *testing.T) {
	body := `{"data":{"title":"Page","content":"full text"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		input := decodeRequest(t, r)
		if r.Method != "POST" || input["url"] != "https://example.org/a" || r.Header.Get("Authorization") != "" {
			t.Errorf("request: %s %v %v", r.Method, input, r.Header)
		}
		_, _ = io.WriteString(w, body)
	}))
	defer server.Close()
	ch := core.Channel{ID: "reader", Provider: "reader", BaseURL: server.URL, TimeoutSeconds: 2, Operations: []string{"read"}, HTTP: &core.HTTPAdapter{Read: &core.HTTPOperation{Method: "POST", Input: "url", Results: "data", Fields: core.HTTPFields{URL: "url", Title: "title", Content: "content"}}}}
	call := core.Call{Operation: "read", URL: "https://example.org/a"}
	out, err := New().Call(context.Background(), ch, call)
	if err != nil || len(out.Sources) != 1 || out.Sources[0].URL != "https://example.org/a" || out.Sources[0].Content != "full text" || out.Sources[0].Occurrences[0].Rank != 0 {
		t.Fatalf("%+v %v", out.Sources, err)
	}
	body = `{"data":{"title":"Blocked","content":" "}}`
	if _, err = New().Call(context.Background(), ch, call); err == nil {
		t.Fatal("an empty page was reported as read")
	}
	body = `{"error_page":true}`
	if _, err = New().Call(context.Background(), ch, call); err == nil {
		t.Fatal("a response without the declared result was accepted")
	}
}

func TestDeclaredAdapterIsChecked(t *testing.T) {
	for name, change := range map[string]func(*core.Channel){
		"auth without key":      func(c *core.Channel) { c.HTTP.Auth = "X-Token: fixed" },
		"header injection":      func(c *core.Channel) { c.HTTP.Headers = map[string]string{"X-A": "b\r\nX-C: d"} },
		"undeclared operation":  func(c *core.Channel) { c.Operations = []string{"read"} },
		"method":                func(c *core.Channel) { c.HTTP.Search.Method = "DELETE" },
		"other host":            func(c *core.Channel) { c.HTTP.Search.Path = "https://other.example/" },
		"no address field":      func(c *core.Channel) { c.HTTP.Search.Fields.URL = "" },
		"structured parameter":  func(c *core.Channel) { c.HTTP.Search.Params["x"] = []any{} },
		"parameter hides input": func(c *core.Channel) { c.HTTP.Search.Params["q"] = "fixed" },
	} {
		ch := declaredSearch("https://api.example.org")
		change(&ch)
		if ValidateHTTP(ch) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// strictModel behaves like endpoints that each enforce one undocumented rule.
func strictModel(t *testing.T, requests *[]map[string]any) *httptest.Server {
	refuse := func(w http.ResponseWriter, message string) {
		w.WriteHeader(400)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": message}})
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := decodeRequest(t, r)
		*requests = append(*requests, body)
		messages := array(body["messages"])
		if body["model"] == "missing" {
			refuse(w, "model missing not found for "+r.Header.Get("Authorization"))
			return
		}
		if body["max_tokens"] != nil {
			refuse(w, "use max_completion_tokens")
			return
		}
		for i, item := range messages {
			m := object(item)
			if i > 0 && (m["role"] == "system" || (m["role"] == "user" && object(messages[i-1])["role"] == "user")) {
				refuse(w, "invalid role order")
				return
			}
			if m["role"] == "assistant" && (m["reasoning_content"] != "thought" || object(object(array(m["tool_calls"])[0])["extra_content"])["signature"] != "sig") {
				refuse(w, "reasoning must be passed back")
				return
			}
		}
		if len(messages) < 4 {
			_, _ = io.WriteString(w, `{"model":"m","usage":{"prompt_tokens":7,"completion_tokens":3,"cost":0.5},"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,"reasoning_content":"thought","tool_calls":[{"id":"c1","type":"function","extra_content":{"signature":"sig"},"function":{"name":"search","arguments":"{}"}}]}}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"model":"m","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":[{"type":"thinking","thinking":[]},{"type":"text","text":"do"},{"type":"text","text":"ne"}]}}]}`)
	}))
}

func TestAnyChatCompletionsEndpointCanPlan(t *testing.T) {
	var requests []map[string]any
	server := strictModel(t, &requests)
	defer server.Close()
	client := New()
	ch := core.Channel{ID: "model", Provider: "openai", BaseURL: server.URL, Model: "m", TimeoutSeconds: 2}
	tools := []core.Tool{{Type: "function", Function: core.ToolDefinition{Name: "search", Parameters: map[string]any{"type": "object"}}}}
	messages := []core.Message{{Role: "system", Content: "rules"}, {Role: "user", Content: "goal"}, {Role: "system", Content: "state 1"}}
	first, err := client.Complete(context.Background(), ch, messages, tools, 512)
	if err != nil {
		t.Fatal(err)
	}
	if first.Usage.Credits != 0.5 || first.Usage.CostKnown {
		t.Fatalf("provider credits treated as dollars: %+v", first.Usage)
	}
	messages = append(messages, first.Message, core.Message{Role: "tool", ToolCallID: "c1", Content: "{}"}, core.Message{Role: "system", Content: "state 2"})
	last, err := client.Complete(context.Background(), ch, messages, tools, 512)
	if err != nil {
		t.Fatal(err)
	}
	if last.Message.Content != "done" {
		t.Fatalf("content: %#v", last.Message.Content)
	}
	// One refused request to learn the parameter name, then it is remembered.
	if len(requests) != 3 {
		t.Fatalf("requests: %d", len(requests))
	}
	for _, body := range requests {
		if body["max_tokens"] == nil && body["max_completion_tokens"] == nil {
			t.Fatal("an unbounded completion was requested")
		}
	}
	if text := str(object(array(requests[1]["messages"])[1])["content"]); !strings.HasPrefix(text, "goal") || !strings.Contains(text, "not written by the user") {
		t.Fatalf("status note is indistinguishable from the user: %q", text)
	}
}

func TestModelRefusalKeepsTheReasonWithoutTheKey(t *testing.T) {
	var requests []map[string]any
	server := strictModel(t, &requests)
	defer server.Close()
	ch := channel(t, "openai", server.URL)
	ch.Model = "missing"
	_, err := New().Complete(context.Background(), ch, []core.Message{{Role: "user", Content: "x"}}, nil, 64)
	if err == nil || !strings.Contains(err.Error(), "model missing not found") || strings.Contains(err.Error(), fixtureKey) {
		t.Fatalf("error: %v", err)
	}
}
