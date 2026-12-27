package provider

import (
	"regexp"
	"strings"

	"github.com/jstar0/soseek/internal/core"
)

var validName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// ValidName keeps provider names usable as option namespaces and CLI values.
func ValidName(name string) bool { return validName.MatchString(name) }

// BuiltIn reports whether a provider has a native adapter. Any other name needs
// an "http" declaration on its channel.
func BuiltIn(name string) bool {
	_, ok := operationSchemas[name]
	return ok || CanPlan(name)
}

// CanPlan reports whether a provider speaks the chat completions protocol used
// by the research planner. "openai" is that protocol at any base URL, not only
// the service of the same name.
func CanPlan(name string) bool { return name == "grok" || name == "openai" }

// KeyOptional allows self-hosted endpoints that have no authentication, and
// services that answer some requests without an account.
func KeyOptional(ch core.Channel) bool {
	return ch.HTTP != nil || ch.Provider == "openai" || ch.Keyless && CanKeyless(ch.Provider)
}

func authHeader(ch core.Channel, key string) (string, string) {
	if key == "" {
		return "", ""
	}
	line := "Authorization: Bearer {key}"
	switch {
	case ch.HTTP != nil && ch.HTTP.Auth != "":
		line = ch.HTTP.Auth
	case ch.Provider == "exa":
		line = "x-api-key: {key}"
	case ch.Provider == "serper":
		line = "X-API-KEY: {key}"
	}
	name, value, _ := strings.Cut(line, ":")
	return strings.TrimSpace(name), strings.ReplaceAll(strings.TrimSpace(value), "{key}", key)
}
