package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/jstar0/soseek/internal/core"
)

// KeylessOperations are what a service with a native adapter offers without an
// account. Each of them documents this and limits it by network address:
// https://docs.exa.ai/reference/exa-mcp
// https://docs.tavily.com/documentation/keyless
// https://docs.firecrawl.dev/rate-limits
var KeylessOperations = []string{"search", "read"}

// CanKeyless reports whether a provider answers requests without a key.
func CanKeyless(name string) bool { return name == "exa" || name == "tavily" || name == "firecrawl" }

// keylessWait is how long a service that refused this network is left alone.
const keylessWait = 600

// keylessError says what a refusal means when there is no key that could be wrong.
// A service may refuse one page (onePage) and still answer everything else.
func keylessError(e *core.Error, onePage bool) *core.Error {
	switch e.HTTPStatus {
	case http.StatusUnauthorized, http.StatusForbidden:
		if onePage && e.HTTPStatus == http.StatusForbidden {
			e.Message = "couldn't read this page without a key"
			return e
		}
		e.Code, e.Message, e.RetryAfterSeconds = "upstream_forbidden", "does not accept requests without a key from this network", keylessWait
	case http.StatusPaymentRequired, http.StatusTooManyRequests:
		e.Code, e.Message, e.Retryable = "upstream_rate_limited", "usage limit reached for requests without a key", true
		if e.RetryAfterSeconds == 0 {
			e.RetryAfterSeconds = keylessWait
		} else if e.RetryAfterSeconds <= 60 {
			unit := "seconds"
			if e.RetryAfterSeconds == 1 {
				unit = "second"
			}
			e.Message = fmt.Sprintf("rate limit reached for requests without a key. Try again in %d %s", e.RetryAfterSeconds, unit)
		}
	}
	return e
}

// exaTool translates a request into a call of Exa's hosted tools, the one place
// where Exa answers without a key. They know fewer options than the API.
func exaTool(op string, body map[string]any) (map[string]any, error) {
	name, arguments, known := "", map[string]any{}, []string{}
	switch op {
	case "search":
		name, known = "web_search_exa", []string{"query", "numResults"}
		arguments["query"], arguments["objective"] = body["query"], body["query"]
		if body["numResults"] != nil {
			arguments["numResults"] = body["numResults"]
		}
	case "contents":
		name, known = "web_fetch_exa", []string{"ids", "text"}
		arguments["urls"], arguments["maxCharacters"] = body["ids"], exaKeylessPage
		if body["text"] != true {
			known = known[:1]
		}
	default:
		return nil, core.E("unsupported_operation", "exa."+op+" needs an Exa API key")
	}
	for option := range body {
		if !slices.Contains(known, option) {
			return nil, core.E("invalid_input", "exa."+option+" needs an Exa API key")
		}
	}
	return map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": arguments}}, nil
}

// Exa returns at most this much page text to one request without a key; a longer
// page takes several, and each counts against the free use.
const (
	exaKeylessPage  = 40_000
	exaKeylessParts = 4
)

func (c *Client) exaKeyless(ctx context.Context, ch core.Channel, op string, body map[string]any) (core.Output, error) {
	call, err := exaTool(op, body)
	if err != nil {
		return core.Output{}, err
	}
	text, raw, err := c.exaText(ctx, ch, call)
	if err != nil {
		return core.Output{}, err
	}
	out := core.Output{Raw: raw}
	if op != "contents" {
		// The list is written for a model, so its form can change. Then another
		// service has to answer; "no results" would be wrong.
		if out.Sources = exaResults(text); len(out.Sources) == 0 && !exaNothing.MatchString(text) {
			return core.Output{}, protocolError("Exa response has no readable results")
		}
		return out, nil
	}
	source, next, ok := exaPage(text)
	if !ok {
		return core.Output{}, protocolError("Exa response has no page")
	}
	// A long page arrives in parts.
	arguments := object(object(call["params"])["arguments"])
	for part := 1; next > 0 && part < exaKeylessParts; part++ {
		arguments["offset"] = next
		text, _, err = c.exaText(ctx, ch, call)
		if err != nil {
			break
		}
		more, after, ok := exaPage(text)
		if !ok || after > 0 && after <= next {
			break
		}
		source.Content, next = source.Content+more.Content, after // cut at a character, not at a line
	}
	if next > 0 {
		out.Warnings = append(out.Warnings, "only the beginning of this long page was read; with an Exa API key soseek reads all of it")
	}
	source.Content = strings.TrimSpace(source.Content)
	out.Sources = []core.Source{source}
	return out, nil
}

// exaText makes one tool call and returns the text of its result.
func (c *Client) exaText(ctx context.Context, ch core.Channel, call map[string]any) (string, []byte, error) {
	m, raw, err := c.request(ctx, ch, "", http.MethodPost, "mcp", call)
	if err != nil {
		return "", nil, err
	}
	result := object(m["result"])
	var text []string
	for _, item := range array(result["content"]) {
		if part := object(item); str(part["type"]) == "text" {
			text = append(text, str(part["text"]))
		}
	}
	if result["isError"] == true {
		e := &core.Error{Code: "upstream_operation_failed", Message: "Exa could not answer this request"}
		if strings.Contains(strings.ToLower(strings.Join(text, " ")), "rate limit") {
			e.HTTPStatus = http.StatusTooManyRequests
			return "", nil, keylessError(e, false)
		}
		return "", nil, e
	}
	if len(text) == 0 {
		return "", nil, protocolError("Exa response has no text")
	}
	return strings.Join(text, "\n"), raw, nil
}

var exaNothing = regexp.MustCompile(`(?i)\A\s*no\b[^\n]{0,40}\bresults?\b`)
var exaResult = regexp.MustCompile(`(?m)(?:\A|^---\n\n)Title: (.*)\nURL: (https?://\S+)\n(?:Published: (.*)\n)?(?:Author: .*\n)?(?:Highlights:|Text:|Summary:)?`)

// exaResults reads the list that Exa's search tool writes for a model.
func exaResults(text string) []core.Source {
	var out []core.Source
	found := exaResult.FindAllStringSubmatchIndex(text, -1)
	part := func(m []int, i int) string {
		if m[2*i] < 0 {
			return ""
		}
		if value := strings.TrimSpace(text[m[2*i]:m[2*i+1]]); value != "N/A" {
			return value
		}
		return ""
	}
	for i, m := range found {
		end := len(text)
		if i+1 < len(found) {
			end = found[i+1][0]
		}
		snippet := strings.ReplaceAll(strings.TrimSpace(text[m[1]:end]), "\n\n...\n\n", "\n")
		out = append(out, core.Source{Title: part(m, 1), URL: part(m, 2), PublishedAt: part(m, 3), Snippet: clip(snippet, searchHighlightCharacters)})
	}
	return out
}

var exaPageHead = regexp.MustCompile(`\A(?:# (.*)\n)?URL: (https?://\S+)\n(?:Published: (.*)\n)?(?:Author: .*\n)?`)
var exaPageRest = regexp.MustCompile(`\n*\[Showing characters \d+ to \d+\. Call web_fetch_exa [^\n]*offset=(\d+)[^\n]*\]\s*\z`)

// exaPage reads the page that Exa's fetch tool writes for a model. A page that
// goes on has the place where its next part starts.
func exaPage(text string) (source core.Source, next int, ok bool) {
	m := exaPageHead.FindStringSubmatchIndex(text)
	if m == nil {
		return source, 0, false
	}
	value := func(i int) string {
		if m[2*i] < 0 {
			return ""
		}
		return strings.TrimSpace(text[m[2*i]:m[2*i+1]])
	}
	content := text[m[1]:]
	if rest := exaPageRest.FindStringSubmatchIndex(content); rest != nil {
		next, _ = strconv.Atoi(content[rest[2]:rest[3]])
		content = content[:rest[0]]
	}
	content = strings.TrimPrefix(content, "\n")
	return core.Source{Title: value(1), URL: value(2), PublishedAt: value(3), Content: content}, next, strings.TrimSpace(content) != ""
}

// clip shortens text to limit characters, at the end of a word where it has them.
func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	end := limit - 1
	for i := end; i > end-40 && i > 0; i-- {
		if unicode.IsSpace(runes[i]) {
			end = i
			break
		}
	}
	return strings.TrimSpace(string(runes[:end])) + "…"
}

// eventData returns the message in a response that was sent as an event stream.
func eventData(stream []byte) []byte {
	var message []byte
	for _, event := range bytes.Split(bytes.ReplaceAll(stream, []byte("\r\n"), []byte("\n")), []byte("\n\n")) {
		var data [][]byte
		for _, line := range bytes.Split(event, []byte("\n")) {
			if value, ok := bytes.CutPrefix(line, []byte("data:")); ok {
				data = append(data, bytes.TrimPrefix(value, []byte(" ")))
			}
		}
		if joined := bytes.Join(data, []byte("\n")); bytes.Contains(joined, []byte(`"jsonrpc"`)) {
			message = joined
		}
	}
	return message
}
