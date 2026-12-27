package local

import (
	"context"
	"errors"
	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/credentials"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func setupPage(s *Service, refusal *error) (setup, *int) {
	changes := new(int)
	return setup{service: s, changed: func() { *changes++ }, check: func(context.Context, core.Channel, string) error { return *refusal }}, changes
}

func TestPrepareOnlyOnce(t *testing.T) {
	s := service(t)
	if s.Configured() {
		t.Fatal("a new computer is configured")
	}
	if err := s.Prepare(true); err != nil {
		t.Fatal(err)
	}
	status, _ := s.Status()
	if want := []string{"exa", "tavily", "firecrawl"}; !reflect.DeepEqual(status.Search, want) || !reflect.DeepEqual(status.Read, want) || !reflect.DeepEqual(status.Keyless, want) {
		t.Fatalf("%+v", status)
	}
	// A service with a key comes first, however late it is added.
	add(t, s, "firecrawl", AddOptions{Key: "k"})
	if status, _ = s.Status(); status.Search[0] != "firecrawl" || !reflect.DeepEqual(status.Keyless, []string{"exa", "tavily"}) {
		t.Fatalf("%+v", status)
	}
	if err := s.StopKeyless(); err != nil {
		t.Fatal(err)
	}
	if err := s.Prepare(true); err != nil {
		t.Fatal(err)
	}
	if status, _ = s.Status(); len(status.Keyless) != 0 || len(status.Search) != 1 {
		t.Fatalf("services came back: %+v", status)
	}
}

func TestSettingsChangedAtOnceAreAllKept(t *testing.T) {
	for range 5 {
		s := service(t)
		var wg sync.WaitGroup
		for _, name := range setupOrder {
			p, err := LoadPreset(name)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if err := s.Prepare(true); err != nil {
						t.Error(err)
					}
					if status, _ := s.Status(); len(status.Search) == 0 {
						t.Error("set up, but without a service")
					}
					if _, err := s.Add(p, AddOptions{Key: "k"}); err != nil {
						t.Error(err)
					}
				}()
			}
		}
		wg.Wait()
		for _, name := range setupOrder {
			ch, added := s.Added(name)
			if _, err := os.Stat(filepath.Join(s.configDir, s.keyFile(name))); !added || ch.KeyFile == "" || err != nil {
				t.Fatalf("%s was lost: %+v %v", name, ch, err)
			}
		}
	}
}

func TestAKeyFromTheConsoleIsDeletedWithTheService(t *testing.T) {
	for name, stop := range map[string]func(*Service) error{
		"use without a key": func(s *Service) error {
			p, _ := LoadPreset("exa")
			_, err := s.Add(p, AddOptions{Keyless: true})
			return err
		},
		"remove": func(s *Service) error { return s.Remove("exa") },
	} {
		t.Run(name, func(t *testing.T) {
			s := service(t)
			add(t, s, "exa", AddOptions{Key: "first"})
			c, err := config.Load(s.ConfigPath())
			if err != nil {
				t.Fatal(err)
			}
			m, err := credentials.New(c)
			if err != nil {
				t.Fatal(err)
			}
			list, _ := m.List()
			if err = m.Set(list[0].ID, "from-the-console"); err != nil {
				t.Fatal(err)
			}
			m.Close()
			saved := filepath.Join(filepath.Dir(c.Database), "credentials", "*.json")
			if found, _ := filepath.Glob(saved); len(found) != 1 {
				t.Fatal("set-up: no saved key", found)
			}
			if err = stop(s); err != nil {
				t.Fatal(err)
			}
			if found, _ := filepath.Glob(saved); len(found) != 0 {
				t.Fatal("the key is still on this computer")
			}
		})
	}
}

func TestKeylessIsOnlyForServicesThatOfferIt(t *testing.T) {
	s := service(t)
	p, _ := LoadPreset("serper")
	if _, err := s.Add(p, AddOptions{Keyless: true}); err == nil {
		t.Fatal("serper was added without a key")
	}
	p, _ = LoadPreset("exa")
	for _, o := range []AddOptions{{Keyless: true, Key: "k"}, {Keyless: true, BaseURL: "https://proxy.example"}} {
		if _, err := s.Add(p, o); err == nil {
			t.Fatalf("%+v was accepted", o)
		}
	}
	ch := add(t, s, "exa", AddOptions{Keyless: true})
	if ch.BaseURL != "https://mcp.exa.ai" || !reflect.DeepEqual(ch.Operations, []string{"search", "read"}) || ch.KeyFile != "" {
		t.Fatalf("%+v", ch)
	}
	// With a key it is the full service again, at its usual address.
	if ch = add(t, s, "exa", AddOptions{Key: "k"}); ch.Keyless || ch.BaseURL != "https://api.exa.ai" || len(ch.Operations) != 5 {
		t.Fatalf("%+v", ch)
	}
}

func TestSetupChecksAKeyBeforeKeepingIt(t *testing.T) {
	s := service(t)
	var refusal error
	page, changes := setupPage(s, &refusal)
	if err := s.Prepare(true); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		err    error
		code   string
		usedUp bool
	}{
		{"wrong key", &core.Error{Code: "upstream_authentication", HTTPStatus: 401}, "key_refused", false},
		{"key not allowed to search", &core.Error{Code: "upstream_forbidden", HTTPStatus: 403}, "key_refused", false},
		{"key in the wrong form", &core.Error{Code: "upstream_invalid_request", HTTPStatus: 422}, "key_refused", false},
		{"service down", &core.Error{Code: "upstream_error", HTTPStatus: 503}, "upstream_unavailable", false},
		{"no connection", &core.Error{Code: "upstream_unavailable"}, "upstream_unavailable", false},
		{"no credit left", &core.Error{Code: "upstream_quota", HTTPStatus: 402}, "", true},
		{"plan used up", &core.Error{Code: "upstream_quota", HTTPStatus: 432}, "", true},
		{"asked too often", &core.Error{Code: "upstream_rate_limited", HTTPStatus: 429}, "", true},
		{"good key", nil, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := page.UseWithoutKey("tavily"); err != nil {
				t.Fatal(err)
			}
			before := *changes
			refusal = tc.err
			result, err := page.AddKey(context.Background(), "tavily", "tvly-1")
			ch, _ := s.Added("tavily")
			_, missing := os.Stat(filepath.Join(s.configDir, s.keyFile("tavily")))
			if tc.code != "" {
				var e *core.Error
				if !errors.As(err, &e) || e.Code != tc.code || !ch.Keyless || *changes != before || !os.IsNotExist(missing) {
					t.Fatalf("%v %+v", err, ch)
				}
				return
			}
			if err != nil || result.UsedUp != tc.usedUp || ch.KeyFile == "" || *changes != before+1 || missing != nil {
				t.Fatalf("%v %+v %+v", err, result, ch)
			}
		})
	}
	for _, key := range []string{"", "  ", "a\nb", strings.Repeat("k", 20_000)} {
		if _, err := page.AddKey(context.Background(), "tavily", key); err == nil {
			t.Fatalf("%.10q was accepted", key)
		}
	}
	if _, err := page.AddKey(context.Background(), "openai", "k"); err == nil {
		t.Fatal("a service that is not on the page was changed")
	}
}

func TestSetupStopsKeylessUseAtOnce(t *testing.T) {
	s := service(t)
	page, changes := setupPage(s, new(error))
	if err := s.Prepare(true); err != nil {
		t.Fatal(err)
	}
	if _, err := page.AddKey(context.Background(), "tavily", "k"); err != nil {
		t.Fatal(err)
	}
	if err := page.StopKeyless(); err != nil || *changes != 2 {
		t.Fatal(err, *changes)
	}
	if status, _ := s.Status(); !reflect.DeepEqual(status.Search, []string{"tavily"}) || len(status.Keyless) != 0 {
		t.Fatalf("%+v", status)
	}
}

func TestSetupNamesEveryServiceItShows(t *testing.T) {
	s := service(t)
	page, _ := setupPage(s, new(error))
	items, err := page.Services()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Title == "" || item.State != "off" || item.FreeEN == "" || item.FreeZH == "" || !strings.HasPrefix(item.KeyURL, "https://") || !strings.HasPrefix(item.BuyURL, "https://") || len(item.Operations) == 0 {
			t.Fatalf("%+v", item)
		}
	}
}
