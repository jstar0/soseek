package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/jstar0/soseek/internal/core"
)

// ValidateHTTP checks a declared adapter before it can receive a request.
func ValidateHTTP(ch core.Channel) error {
	adapter := ch.HTTP
	if adapter.Search == nil && adapter.Read == nil {
		return fmt.Errorf("http needs a search or read operation")
	}
	if adapter.Auth != "" {
		name, value, ok := strings.Cut(adapter.Auth, ":")
		if !ok || !headerName.MatchString(strings.TrimSpace(name)) || !strings.Contains(value, "{key}") || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf(`http.auth must look like "Header-Name: {key}"`)
		}
	}
	for name, value := range adapter.Headers {
		if !headerName.MatchString(name) || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("http.headers contains an invalid header")
		}
	}
	for _, id := range ch.Operations {
		if httpOperation(adapter, id) == nil {
			return fmt.Errorf("http does not declare operation %s", id)
		}
	}
	for id, op := range map[string]*core.HTTPOperation{"search": adapter.Search, "read": adapter.Read} {
		if op == nil {
			continue
		}
		if op.Method != "" && op.Method != http.MethodGet && op.Method != http.MethodPost {
			return fmt.Errorf("http.%s.method must be GET or POST", id)
		}
		if op.Input == "" {
			return fmt.Errorf("http.%s.input must name the request parameter", id)
		}
		if _, err := endpoint(ch.BaseURL, op.Path); err != nil || strings.Contains(op.Path, "?") {
			return fmt.Errorf("http.%s.path is invalid", id)
		}
		if id == "search" && op.Fields.URL == "" {
			return fmt.Errorf("http.search.fields.url is required")
		}
		if id == "read" && op.Fields.Content == "" {
			return fmt.Errorf("http.read.fields.content is required")
		}
		if op.MaxLimit < 0 {
			return fmt.Errorf("http.%s.max_limit cannot be negative", id)
		}
		for name, value := range op.Params {
			if paramSchema(value) == nil {
				return fmt.Errorf("http.%s.params.%s must be a string, number, or boolean", id, name)
			}
			if name == op.Input || name == op.Limit || name == "query" || name == "url" || name == "limit" {
				return fmt.Errorf("http.%s.params.%s conflicts with a standard input", id, name)
			}
		}
	}
	return nil
}

var headerName = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

func httpOperation(adapter *core.HTTPAdapter, id string) *core.HTTPOperation {
	switch id {
	case "search":
		return adapter.Search
	case "read":
		return adapter.Read
	}
	return nil
}

func paramSchema(value any) schema {
	switch value.(type) {
	case string:
		return schema{"type": "string"}
	case bool:
		return b()
	case float64, json.Number, int:
		return schema{"type": "number"}
	}
	return nil
}

func httpSchema(id string, op *core.HTTPOperation) schema {
	input := map[string]string{"search": "query", "read": "url"}[id]
	props := map[string]any{input: s()}
	if op.Limit != "" {
		// The advertised range is soseek's own; the adapter clamps to max_limit.
		props["limit"] = i(1, 50)
	}
	for name, value := range op.Params {
		props[name] = paramSchema(value)
	}
	return o(props, input)
}

func httpOperations(provider string, adapter *core.HTTPAdapter) []core.Operation {
	out := []core.Operation{}
	for _, id := range []string{"read", "search"} {
		if op := httpOperation(adapter, id); op != nil {
			out = append(out, core.Operation{ID: id, Description: provider + " " + id + " (declared in configuration)", Schema: httpSchema(id, op)})
		}
	}
	return out
}

// prepareHTTP validates caller input and returns the exact wire parameters.
func prepareHTTP(ch core.Channel, call core.Call) (*core.HTTPOperation, map[string]any, error) {
	id := strings.TrimPrefix(call.Operation, ch.Provider+".")
	op := httpOperation(ch.HTTP, id)
	if op == nil {
		return nil, nil, core.E("unsupported_operation", "operation is not declared for this provider")
	}
	limit := call.Limit
	if op.Limit == "" {
		limit = 0 // the service has no result count; the engine trims the list
	}
	call.Limit = 0
	if limit > 0 {
		input := map[string]any{"limit": limit}
		for name, value := range call.Input {
			input[name] = value
		}
		call.Input = input
	}
	input, err := prepare(ch.Provider, id, call, httpSchema(id, op))
	if err != nil {
		return nil, nil, err
	}
	wire := map[string]any{}
	for name, value := range op.Params {
		wire[name] = value
	}
	for name, value := range input {
		switch name {
		case "query", "url":
			wire[op.Input] = value
		case "limit":
			if n := num(value); op.MaxLimit > 0 && n > float64(op.MaxLimit) {
				value = op.MaxLimit
			}
			wire[op.Limit] = value
		default:
			wire[name] = value
		}
	}
	return op, wire, nil
}

func (c *Client) httpCall(ctx context.Context, ch core.Channel, key, id string, op *core.HTTPOperation, wire map[string]any) (core.Output, error) {
	method, path := http.MethodGet, op.Path
	var body any
	if op.Method == http.MethodPost {
		method, body = http.MethodPost, wire
	} else {
		query := url.Values{}
		for name, value := range wire {
			if n, ok := value.(float64); ok {
				value = strconv.FormatFloat(n, 'f', -1, 64) // never 1e+06
			}
			query.Set(name, fmt.Sprint(value))
		}
		path += "?" + query.Encode()
	}
	m, raw, err := c.request(ctx, ch, key, method, path, body)
	if err != nil {
		return core.Output{}, err
	}
	found, ok := walk(m, op.Results)
	var items []any
	switch value := found.(type) {
	case []any:
		items = value
	case map[string]any:
		if id == "read" {
			items = []any{value}
		} else {
			ok = false
		}
	default:
		ok = false
	}
	if !ok {
		return core.Output{}, protocolError(fmt.Sprintf("%s response has no result at %q", ch.Provider, op.Results))
	}
	field := func(item any, path string) string {
		if path == "" {
			return ""
		}
		value, _ := walk(item, path)
		return str(value)
	}
	out := core.Output{Raw: raw, Usage: usage(m)}
	for _, item := range items {
		source := core.Source{URL: field(item, op.Fields.URL), Title: field(item, op.Fields.Title), Snippet: field(item, op.Fields.Snippet), Content: field(item, op.Fields.Content), PublishedAt: field(item, op.Fields.Published)}
		if source.URL == "" && id == "read" {
			source.URL = str(wire[op.Input])
		}
		if source.URL != "" {
			out.Sources = append(out.Sources, source)
		}
	}
	if id == "read" && (len(out.Sources) == 0 || strings.TrimSpace(out.Sources[0].Content) == "") {
		return core.Output{}, protocolError(ch.Provider + " returned no page content")
	}
	return out, nil
}

// walk follows a dotted path through JSON objects; an empty path is the root.
func walk(value any, path string) (any, bool) {
	if path == "" {
		return value, true
	}
	for _, name := range strings.Split(path, ".") {
		next, ok := object(value)[name]
		if !ok {
			return nil, false
		}
		value = next
	}
	return value, true
}

// wrapsRefusal recognizes a gateway that reports the 403 of the model behind it as
// its own trouble. The same request would be refused again.
func wrapsRefusal(body io.Reader) bool {
	data, _ := io.ReadAll(io.LimitReader(body, 16<<10))
	var m map[string]any
	return json.Unmarshal(data, &m) == nil && strings.Contains(strings.ToLower(str(object(m["error"])["message"])), "forbidden")
}

// rejectionDetail keeps the reason an endpoint gave for refusing a request, so a
// wrong model name or a disabled format can be fixed. It applies only where the
// operator chose the endpoint, and never to authentication failures, whose text
// can identify an account.
func rejectionDetail(ch core.Channel, status int, body io.Reader, key string) string {
	if ch.HTTP == nil && ch.Provider != "openai" {
		return ""
	}
	if status != 400 && status != 404 && status != 422 {
		return ""
	}
	data, _ := io.ReadAll(io.LimitReader(body, 16<<10))
	var m map[string]any
	if json.Unmarshal(data, &m) != nil {
		return ""
	}
	text := firstString(m, "message", "detail", "error")
	if nested := object(m["error"]); nested != nil {
		text = str(nested["message"])
	}
	if key != "" {
		text = strings.ReplaceAll(text, key, "[REDACTED]")
	}
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if runes := []rune(text); len(runes) > 240 {
		text = string(runes[:240]) + "…"
	}
	return text
}
