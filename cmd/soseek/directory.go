package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jstar0/soseek/internal/core"
)

// The plain views of providers, operations and usage are for reading: they name
// what can be used and how, without the JSON schemas that --json returns.

func (a *app) providersText(view any) {
	root, _ := view.(map[string]any)
	type service struct {
		name, about, reason string
		operations          []string
		available           bool
	}
	services := []*service{}
	channels, _ := root["channels"].([]any)
	for _, item := range channels {
		channel, _ := item.(map[string]any)
		name, _ := channel["provider"].(string)
		i := slices.IndexFunc(services, func(s *service) bool { return s.name == name })
		if i < 0 {
			i = len(services)
			services = append(services, &service{name: name})
		}
		s := services[i]
		if available, ok := channel["available"].(bool); available || !ok {
			s.available = true
		} else if s.reason == "" {
			s.reason, _ = channel["unavailable_reason"].(string)
		}
		if about, _ := channel["about"].(string); s.about == "" {
			s.about = about
		}
		operations, _ := channel["declared_operations"].([]any)
		for _, operation := range operations {
			name := fmt.Sprint(operation)
			if name == "planner" {
				name = "research model"
			}
			if !slices.Contains(s.operations, name) {
				s.operations = append(s.operations, name)
			}
		}
	}
	if len(services) == 0 {
		fmt.Fprintln(a.out, "No services are connected. Run soseek setup.")
		return
	}
	width := 0
	for _, s := range services {
		width = max(width, len(s.name))
	}
	for _, s := range services {
		line := fmt.Sprintf("%-*s  %s", width, s.name, strings.Join(s.operations, ", "))
		if s.about != "" {
			line += " · " + s.about
		}
		if !s.available {
			line += " · not available now"
			if s.reason != "" {
				line += ": " + strings.ReplaceAll(s.reason, "_", " ")
			}
		}
		fmt.Fprintln(a.out, a.clean(line))
	}
	fmt.Fprintln(a.out, "\nOptions of one service: soseek operations NAME")
}

func (a *app) operationsText(name string, view any) {
	root, _ := view.(map[string]any)
	operations, _ := root["operations"].([]any)
	// Searching is what most callers look up; the rest would be several times as
	// long, so it is named and shown on request.
	id := func(item any) string {
		operation, _ := item.(map[string]any)
		id, _ := operation["id"].(string)
		return id
	}
	others := []string{}
	if slices.ContainsFunc(operations, func(item any) bool { return id(item) == "search" }) {
		for _, item := range operations {
			if name := id(item); name != "search" && name != "read" && name != "planner" {
				others = append(others, name)
			}
		}
	}
	for _, item := range operations {
		id := id(item)
		if id == "planner" || slices.Contains(others, id) {
			continue
		}
		operation, _ := item.(map[string]any)
		schema, _ := operation["input_schema"].(map[string]any)
		given := "" // the argument that the command itself takes
		switch id {
		case "search":
			given = "query"
			fmt.Fprintf(a.out, "%s: soseek search \"QUERY\" --provider %s --opt %s.NAME=VALUE\n", id, name, name)
		case "read":
			given = "url"
			fmt.Fprintf(a.out, "%s: soseek read URL --provider %s\n", id, name)
		default:
			fmt.Fprintf(a.out, "%s: soseek call %s.%s --input FILE\n", id, name, id)
		}
		required := listed(schema["required"])
		properties, _ := schema["properties"].(map[string]any)
		for _, key := range keys(properties) {
			if key == given {
				continue
			}
			mark := ""
			if slices.Contains(required, key) {
				mark = " (required)"
			}
			fmt.Fprintln(a.out, a.clean("  "+key+mark+": "+shape(properties[key])))
		}
	}
	if len(others) > 0 {
		fmt.Fprintln(a.out, a.clean(fmt.Sprintf("Also: %s. See soseek operations %s.%s", strings.Join(others, ", "), name, others[0])))
	}
}

// shape writes a JSON schema in a few words.
func shape(value any) string {
	schema, _ := value.(map[string]any)
	if options := listed(schema["enum"]); len(options) > 0 {
		return strings.Join(options, "|")
	}
	if options, ok := schema["anyOf"].([]any); ok {
		out := []string{}
		for _, option := range options {
			if text := shape(option); !slices.Contains(out, text) {
				out = append(out, text)
			}
		}
		return strings.Join(out, " or ")
	}
	switch schema["type"] {
	case "string":
		return "text"
	case "boolean":
		return "true|false"
	case "integer", "number":
		low, hasLow := schema["minimum"].(float64)
		high, hasHigh := schema["maximum"].(float64)
		if hasLow && hasHigh {
			return fmt.Sprintf("%.0f to %.0f", low, high)
		}
		return "number"
	case "array":
		return "list of " + shape(schema["items"])
	case "object":
		properties, _ := schema["properties"].(map[string]any)
		if len(properties) == 0 {
			return "object"
		}
		out := []string{}
		for _, key := range keys(properties) {
			out = append(out, key+": "+shape(properties[key]))
		}
		return "{" + strings.Join(out, ", ") + "}"
	}
	return "any value"
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for key := range m {
		out = append(out, key)
	}
	slices.Sort(out)
	return out
}

func listed(value any) []string {
	list, _ := value.([]any)
	out := []string{}
	for _, item := range list {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

func (a *app) usageText(view any) {
	root, _ := view.(map[string]any)
	micros := func(key string) int64 { v, _ := root[key].(float64); return int64(v) }
	reported, estimated, reserved := micros("reported_micros"), micros("estimated_micros"), micros("reserved_micros")
	if estimated < 50 {
		estimated = 0
	}
	day, _ := root["utc_day"].(string)
	fmt.Fprintf(a.out, "Today (%s, UTC): $%s", a.clean(day), dollars(reported+estimated))
	if estimated > 0 {
		fmt.Fprintf(a.out, " at most: $%s reported by the services and $%s estimated.\nWithout a reported cost or a price, a call counts as the most it can cost", dollars(reported), dollars(estimated))
	}
	fmt.Fprintln(a.out, ".")
	if n := micros("unsettled_attempts"); n > 0 {
		fmt.Fprintf(a.out, "Calls with an unconfirmed cost: %d, up to $%s.\n", n, dollars(reserved))
	}
}

// spent tells an estimate from a ceiling: a call whose service reported neither
// a cost nor anything that has a price counts as the most it can cost.
func spent(r core.Result) string {
	u := r.Usage
	total := u.ReportedMicros + u.EstimatedMicros
	if total < 50 {
		total = 0 // free services count one millionth, only so that a limit applies
	}
	text := "$" + dollars(total)
	if total > 0 && u.EstimatedMicros > 0 {
		word := "about "
		for _, attempt := range r.Attempts {
			if e := attempt.Usage.EstimatedMicros; e >= 50 && e == attempt.MaxMicros {
				word = "at most "
			}
		}
		text = word + text
	}
	if u.UnsettledAttempts > 0 && u.ReservedMicros >= 50 {
		text += fmt.Sprintf(", up to $%s more not confirmed", dollars(u.ReservedMicros))
	}
	return text
}
