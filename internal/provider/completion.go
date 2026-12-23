package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

// Complete sends the persisted conversation supplied by the executor. It never
// executes, replays, or synthesizes a tool call on the model's behalf.
func (c *Client) Complete(ctx context.Context, ch core.Channel, messages []core.Message, tools []core.Tool, maxTokens int) (core.Completion, error) {
	if !CanPlan(ch.Provider) {
		return core.Completion{}, core.E("unsupported_operation", "planner completion requires a chat completions channel")
	}
	if ch.Model == "" {
		return core.Completion{}, core.E("configuration_error", "planner channel requires a model")
	}
	if len(messages) == 0 {
		return core.Completion{}, core.E("invalid_input", "planner conversation is empty")
	}
	if maxTokens <= 0 {
		maxTokens = 2048
	}
	if maxTokens > 32768 {
		return core.Completion{}, core.E("invalid_input", "planner max_tokens exceeds 32768")
	}
	key, err := c.credential(ch)
	if err != nil {
		return core.Completion{}, err
	}
	timeout := time.Duration(ch.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	generic := ch.Provider == "openai"
	if generic {
		messages = portableMessages(messages)
	}
	body := map[string]any{"model": ch.Model, "messages": messages, "stream": false}
	if len(tools) > 0 {
		body["tools"] = tools
		body["tool_choice"] = "auto"
		if !generic {
			body["parallel_tool_calls"] = true
		}
	}
	m, err := c.completeBounded(ctx, ch, key, body, maxTokens, generic)
	if err != nil {
		return core.Completion{}, err
	}
	choices := array(m["choices"])
	if len(choices) == 0 {
		return core.Completion{}, &core.Error{Code: "upstream_protocol_error", Message: "planner response has no completion choice", Uncertain: true}
	}
	choice := object(choices[0])
	message := object(choice["message"])
	if message == nil {
		return core.Completion{}, &core.Error{Code: "upstream_protocol_error", Message: "planner response has no assistant message", Uncertain: true}
	}
	encoded, _ := json.Marshal(message)
	var result core.Message
	if err := json.Unmarshal(encoded, &result); err != nil || result.Role != "assistant" {
		return core.Completion{}, &core.Error{Code: "upstream_protocol_error", Message: "planner returned an invalid assistant message", Uncertain: true}
	}
	if generic {
		result.Original = encoded
		result.Content = plainContent(result.Content)
	}
	seen := map[string]bool{}
	for _, call := range result.ToolCalls {
		if call.Type != "function" || call.ID == "" || call.Function.Name == "" || !json.Valid([]byte(call.Function.Arguments)) || seen[call.ID] {
			return core.Completion{}, &core.Error{Code: "upstream_protocol_error", Message: "planner returned malformed or duplicate function calls", Uncertain: true}
		}
		seen[call.ID] = true
	}
	return core.Completion{Message: result, Usage: usage(m), Model: str(m["model"]), FinishReason: str(choice["finish_reason"])}, nil
}

// completeBounded always sends an output limit. Endpoints disagree on its name:
// most document max_tokens, while OpenAI reasoning models reject it and require
// max_completion_tokens. max_tokens goes first because an endpoint that ignored
// an unknown limit would run unbounded, whereas a rejection is explicit and not
// billed. Only such a definite rejection is followed by the other name.
func (c *Client) completeBounded(ctx context.Context, ch core.Channel, key string, body map[string]any, maxTokens int, negotiate bool) (map[string]any, error) {
	name := "max_tokens"
	if known, ok := c.tokenLimits.Load(ch.ID); ok && negotiate {
		name = known.(string)
	}
	body[name] = maxTokens
	m, _, err := c.request(ctx, ch, key, http.MethodPost, "chat/completions", body)
	if !negotiate || name != "max_tokens" || !definiteRejection(err) {
		return m, err
	}
	delete(body, name)
	name = "max_completion_tokens"
	body[name] = maxTokens
	m, _, second := c.request(ctx, ch, key, http.MethodPost, "chat/completions", body)
	if second != nil {
		if definiteRejection(second) {
			return nil, err // the limit name was not the problem; report the first reason
		}
		return nil, second
	}
	c.tokenLimits.Store(ch.ID, name)
	return m, nil
}

func definiteRejection(err error) bool {
	var e *core.Error
	return errors.As(err, &e) && (e.HTTPStatus == 400 || e.HTTPStatus == 422)
}

// portableMessages keeps one leading system message. Many chat templates reject
// or ignore system messages later in a conversation, so the executor's status
// notes become user turns and adjacent user turns are joined.
func portableMessages(messages []core.Message) []core.Message {
	out := make([]core.Message, 0, len(messages))
	for index, m := range messages {
		text, isText := m.Content.(string)
		if m.Role == "system" && index > 0 && isText {
			m.Role = "user"
			text = "[soseek status, not written by the user]\n" + text
			m.Content = text
		}
		if last := len(out) - 1; m.Role == "user" && isText && last >= 0 && out[last].Role == "user" {
			if previous, ok := out[last].Content.(string); ok {
				out[last].Content = previous + "\n\n" + text
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

// plainContent joins the text parts of a structured message body.
func plainContent(content any) any {
	parts, ok := content.([]any)
	if !ok {
		return content
	}
	var text []string
	for _, part := range parts {
		if value := object(part); str(value["type"]) == "text" {
			text = append(text, str(value["text"]))
		}
	}
	return strings.Join(text, "")
}
