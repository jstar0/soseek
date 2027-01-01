package local

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/credentials"
	"github.com/jstar0/soseek/internal/private"
)

func service(t *testing.T) *Service {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, err := Open()
	if err != nil {
		t.Skip(err)
	}
	return s
}

func add(t *testing.T, s *Service, name string, o AddOptions) core.Channel {
	t.Helper()
	p, err := LoadPreset(name)
	if err != nil {
		t.Fatal(err)
	}
	ch, err := s.Add(p, o)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return ch
}

func TestEveryPresetMakesAValidService(t *testing.T) {
	for _, name := range Presets() {
		t.Run(name, func(t *testing.T) {
			s := service(t)
			o := AddOptions{Key: "k"}
			if name == "searxng" {
				o = AddOptions{BaseURL: "http://127.0.0.1:8888/"}
			}
			p, _ := LoadPreset(name)
			if p.IsModel() {
				o.Model = "m"
			}
			add(t, s, name, o)
			// The stored file is an ordinary soseekd configuration.
			c, err := config.Load(s.ConfigPath())
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Channels) != 1 || c.Channels[0].Provider != name || (c.PlannerChannel == name) != p.IsModel() {
				t.Fatalf("%+v", c)
			}
			if p.Key != "none" && (p.KeyURL == "" || p.KeyEnv == "") {
				t.Fatal("a user cannot tell where to get this key")
			}
		})
	}
}

func TestAddReplaceAndRemove(t *testing.T) {
	s := service(t)
	if _, err := s.fingerprint(); !errors.Is(err, ErrNotConfigured) {
		t.Fatal(err)
	}
	add(t, s, "serper", AddOptions{Key: "one"})
	add(t, s, "exa", AddOptions{Key: "two"})
	add(t, s, "openai", AddOptions{Model: "m", BaseURL: "http://127.0.0.1:1234/v1"})
	before, _ := s.fingerprint()
	st, err := s.Status()
	if err != nil || !reflect.DeepEqual(st.Search, []string{"serper", "exa"}) || !reflect.DeepEqual(st.Read, []string{"exa"}) || st.ResearchModel != "openai m" || st.DailyLimitUSD != "5.000000" {
		t.Fatalf("%+v %v", st, err)
	}
	// A new key in the same place must reach a service that is already running.
	add(t, s, "exa", AddOptions{Key: "three"})
	if after, _ := s.fingerprint(); after == before {
		t.Fatal("a replaced key went unnoticed")
	}
	key := filepath.Join(s.configDir, "keys", "exa.key")
	if info, err := os.Stat(key); err != nil || !private.Mode(info, 0600) {
		t.Fatalf("key file: %v %v", info, err)
	}
	b, _ := os.ReadFile(s.ConfigPath())
	if strings.Contains(string(b), "three") {
		t.Fatal("the key was copied into the settings")
	}
	add(t, s, "grok", AddOptions{Key: "g", Model: "g1"})
	if c, _ := s.read(); c.PlannerChannel != "grok" || !reflect.DeepEqual(c.PlannerFallbacks, []string{"openai"}) {
		t.Fatalf("research models: %s then %v", c.PlannerChannel, c.PlannerFallbacks)
	}
	if err = s.Remove("grok"); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.read(); c.PlannerChannel != "openai" || len(c.PlannerFallbacks) != 0 {
		t.Fatalf("after removal: %s then %v", c.PlannerChannel, c.PlannerFallbacks)
	}
	if err = s.Remove("exa"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(key); !os.IsNotExist(err) {
		t.Fatal("the key survived removal")
	}
	if err = s.Remove("openai"); err != nil {
		t.Fatal(err)
	}
	if st, _ = s.Status(); !reflect.DeepEqual(st.Search, []string{"serper"}) || st.ResearchModel != "" {
		t.Fatalf("%+v", st)
	}
	if s.Remove("exa") == nil {
		t.Fatal("removed twice")
	}
}

func TestRejectedServiceLeavesNoKey(t *testing.T) {
	s := service(t)
	p, _ := LoadPreset("exa")
	if _, err := s.Add(p, AddOptions{Key: "k", BaseURL: "http://remote.example"}); err == nil {
		t.Fatal("a key would travel without encryption")
	}
	if entries, _ := os.ReadDir(filepath.Join(s.configDir, "keys")); len(entries) != 0 {
		t.Fatal("a rejected service left its key behind")
	}
}

func TestSpendingLimits(t *testing.T) {
	s := service(t)
	ch := add(t, s, "openai", AddOptions{Key: "k", Model: "costly", Prices: &core.Prices{InputPerMillion: 5, OutputPerMillion: 25}})
	if ch.CostBounds["planner"] != 48_000*5+8192*25 {
		t.Fatalf("ceiling %d does not follow the price", ch.CostBounds["planner"])
	}
	usual, _ := s.read()
	if usual.Limits.DefaultRunMicros < 4*ch.CostBounds["planner"] || usual.Limits.DailyMicros != defaultDailyMicros {
		t.Fatalf("%+v", usual.Limits)
	}
	if err := s.SetDailyLimit(10_000); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.read(); c.Limits.DefaultRunMicros != 10_000 || c.Limits.MaxRunMicros != 10_000 {
		t.Fatalf("a task may exceed the day: %+v", c.Limits)
	}
	if err := s.SetDailyLimit(defaultDailyMicros); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.read(); c.Limits != usual.Limits {
		t.Fatalf("raising the limit again did not restore task budgets: %+v", c.Limits)
	}
	// A smaller budget chosen by hand is not undone by an unrelated change.
	own, _ := s.read()
	own.Limits.DefaultRunMicros = 900_000
	if err := s.write(own); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDailyLimit(10_000_000); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.read(); c.Limits.DefaultRunMicros != 900_000 {
		t.Fatalf("a hand-set budget changed to %d", c.Limits.DefaultRunMicros)
	}
	// A model on this computer costs nothing.
	if ch = add(t, s, "openai", AddOptions{Model: "own", BaseURL: "http://127.0.0.1:1234/v1"}); ch.CostBounds["planner"] != 1 {
		t.Fatalf("local model priced at %d", ch.CostBounds["planner"])
	}
}

func TestServiceDescriptionCannotChooseASecret(t *testing.T) {
	const good = `{"name":"mine","title":"Mine","channel":{"base_url":"https://api.example.org","operations":["search"],"cost_bounds_micros":{"search":1000},"http":{"search":{"path":"s","input":"q","results":"items","fields":{"url":"link"}}}}}`
	write := func(text string) string {
		path := filepath.Join(t.TempDir(), "service.json")
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	p, err := ReadPreset(write(good))
	if err != nil {
		t.Fatal(err)
	}
	s := service(t)
	if _, err = s.Add(p, AddOptions{Key: "k"}); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Status(); !reflect.DeepEqual(st.Search, []string{"mine"}) {
		t.Fatalf("%+v", st)
	}
	// A free service may say so.
	free, err := ReadPreset(write(strings.Replace(good, `{"search":1000}`, `{"search":0}`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if ch, err := service(t).Add(free, AddOptions{About: " our  handbook "}); err != nil || ch.About != "our handbook" {
		t.Fatalf("%+v %v", ch, err)
	}
	for name, text := range map[string]string{
		"key file":     strings.Replace(good, `"base_url"`, `"key_file":"/etc/secret","base_url"`, 1),
		"key variable": strings.Replace(good, `"base_url"`, `"key_env":"AWS_SECRET","base_url"`, 1),
		"usual key":    strings.Replace(good, `"title"`, `"key_env":"EXA_API_KEY","title"`, 1),
		"no name":      strings.Replace(good, `"name":"mine",`, "", 1),
		"typo":         strings.Replace(good, `"title"`, `"tittle"`, 1),
	} {
		if _, err := ReadPreset(write(text)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestModelDescriptionWithoutCosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.json")
	if err := os.WriteFile(path, []byte(`{"name":"openai","title":"X","channel":{"base_url":"http://127.0.0.1:1/v1","operations":["planner"]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := ReadPreset(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service(t).Add(p, AddOptions{Model: "m"}); err != nil {
		t.Fatal(err)
	}
}

func TestNewKeyBeatsAdminPageOverride(t *testing.T) {
	s := service(t)
	add(t, s, "exa", AddOptions{Key: "first"})
	key := func() string {
		t.Helper()
		c, err := config.Load(s.ConfigPath())
		if err != nil {
			t.Fatal(err)
		}
		m, err := credentials.New(c)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		if list, _ := m.List(); !list[0].Overridden {
			if err = m.Set(list[0].ID, "from-admin-page"); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = m.Set(list[0].ID, "from-admin-page") }()
			_ = m.Reset(list[0].ID)
		}
		value, err := m.ReadKey(c.Channels[0])
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	if key() != "first" || key() != "from-admin-page" {
		t.Fatal("set-up: the override is not in effect")
	}
	add(t, s, "exa", AddOptions{Key: "second"})
	if got := key(); got != "second" {
		t.Fatalf("the new key is ignored in favour of %q", got)
	}
}

func TestOldPageLimitIsRaised(t *testing.T) {
	s := service(t)
	add(t, s, "exa", AddOptions{Key: "k"})
	for stored, want := range map[int]int{60_000: 400_000, 90_000: 90_000} {
		c, err := s.read()
		if err != nil {
			t.Fatal(err)
		}
		c.Limits.MaxChars = stored
		if err = s.write(c); err != nil {
			t.Fatal(err)
		}
		if c, err = s.load(); err != nil || c.Limits.MaxChars != want {
			t.Errorf("stored %d: got %d, want %d (%v)", stored, c.Limits.MaxChars, want, err)
		}
	}
}
