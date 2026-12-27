package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func TestRejectUnsafeConfiguration(t *testing.T) {
	c := core.Config{Channels: []core.Channel{{ID: "example", Provider: "exa", BaseURL: "https://api.example.org", KeyEnv: "EXA_KEY", Operations: []string{"search"}, CostBounds: map[string]int64{"search": 1000}}}}
	Defaults(&c)
	if e := Validate(c); e != nil {
		t.Fatal(e)
	}
	for _, base := range []string{"http://api.example.org", "https://user:pass@example.org", "https://example.org?secret=token"} {
		cc := c
		cc.Channels = append([]core.Channel(nil), c.Channels...)
		cc.Channels[0].BaseURL = base
		if Validate(cc) == nil {
			t.Fatal("accepted unsafe upstream URL", base)
		}
	}
	c.Channels[0].CostBounds = nil
	if Validate(c) == nil {
		t.Fatal("accepted operation with no cost bound")
	}
}
func TestOnlyBraveResultsAreNotKeptByDefault(t *testing.T) {
	keep := true
	c := core.Config{Channels: []core.Channel{{ID: "a", Provider: "brave"}, {ID: "b", Provider: "exa"}, {ID: "c", Provider: "brave", StoreResults: &keep}}}
	Defaults(&c)
	if c.Channels[0].Keeps() || !c.Channels[1].Keeps() || !c.Channels[2].Keeps() {
		t.Fatalf("%+v", c.Channels)
	}
}

func TestUnknownConfigFieldsRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"channels":[],"typo_in_limits":10}`), 0600)
	if _, e := Load(p); e == nil {
		t.Fatal("unknown field ignored")
	}
}

func TestTrustedProxyCIDRs(t *testing.T) {
	c := core.Config{}
	Defaults(&c)
	for _, proxy := range []string{"bad", "0.0.0.0/0", "::/0"} {
		c.TrustedProxies = []string{proxy}
		if Validate(c) == nil {
			t.Fatalf("accepted invalid proxy allowlist %q", proxy)
		}
	}
	c.TrustedProxies = []string{"172.30.4.1/32", "fd00::1/128"}
	if err := Validate(c); err != nil {
		t.Fatal(err)
	}
}

func TestProvidersComeFromConfiguration(t *testing.T) {
	declared := &core.HTTPAdapter{Search: &core.HTTPOperation{Path: "s", Input: "q", Results: "items", Fields: core.HTTPFields{URL: "url"}}}
	channel := func(provider string) core.Channel {
		return core.Channel{ID: provider, Provider: provider, BaseURL: "https://api.example.org", KeyEnv: "K", Operations: []string{"search"}, CostBounds: map[string]int64{"search": 1000}}
	}
	check := func(channels ...core.Channel) error {
		c := core.Config{Channels: channels}
		Defaults(&c)
		return Validate(c)
	}
	mine := channel("mine")
	if check(mine) == nil {
		t.Fatal("an unknown provider was accepted without a description")
	}
	mine.HTTP = declared
	if err := check(mine); err != nil {
		t.Fatal(err)
	}
	mine.KeyEnv = ""
	if err := check(mine); err != nil {
		t.Fatal("a service without authentication was refused:", err)
	}
	exa := channel("exa")
	exa.HTTP = declared
	if check(exa) == nil {
		t.Fatal("a description replaced a built-in adapter")
	}
	other := mine
	other.ID, other.HTTP = "mine-2", &core.HTTPAdapter{Search: &core.HTTPOperation{Path: "t", Input: "q", Results: "items", Fields: core.HTTPFields{URL: "url"}}}
	if check(mine, other) == nil {
		t.Fatal("one provider name described two services")
	}
	model := core.Channel{ID: "model", Provider: "openai", BaseURL: "https://models.example.org/v1", Model: "m", Operations: []string{"planner"}, CostBounds: map[string]int64{"planner": 1000}}
	for provider, valid := range map[string]bool{"openai": true, "grok": true, "exa": false} {
		model.Provider, model.KeyEnv = provider, "K"
		c := core.Config{PlannerChannel: "model", Channels: []core.Channel{model}}
		Defaults(&c)
		if (Validate(c) == nil) != valid {
			t.Errorf("planner %s: valid should be %t", provider, valid)
		}
	}
}
