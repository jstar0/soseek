package local

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jstar0/soseek/internal/api"
	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/provider"
)

// setupOrder is the order of the setup page: first what also works without a key.
var setupOrder = []string{"exa", "tavily", "firecrawl", "serper", "brave", "jina"}

// Configured reports whether this computer has ever been set up, even if every
// service was removed again.
func (s *Service) Configured() bool {
	_, err := os.Stat(s.ConfigPath())
	return !errors.Is(err, os.ErrNotExist)
}

func (s *Service) fresh() core.Config {
	c := core.Config{Listen: "127.0.0.1:0", Database: filepath.Join(s.stateDir, "soseek.db"), ArtifactDir: filepath.Join(s.stateDir, "artifacts"), Limits: core.Limits{DailyMicros: defaultDailyMicros, MaxDeadline: 300}}
	config.Defaults(&c)
	c.SearchOrder, c.ReadOrder = nil, nil
	return c
}

// Prepare sets up a computer for the first time and changes nothing later. With
// keyless, every service that answers without a key is used that way. The settings
// are written once, so an interrupted setup starts over.
func (s *Service) Prepare(keyless bool) error {
	release, err := s.hold()
	if err != nil {
		return err
	}
	defer release()
	if s.Configured() {
		return nil
	}
	c := s.fresh()
	for _, name := range setupOrder {
		p, err := LoadPreset(name)
		if err != nil {
			return err
		}
		if keyless && p.Keyless != nil {
			ch, err := channel(p, AddOptions{Keyless: true})
			if err != nil {
				return err
			}
			c.Channels = append(c.Channels, ch)
		}
	}
	return s.write(c)
}

// StopKeyless removes every service that is used without a key.
func (s *Service) StopKeyless() error {
	release, err := s.hold()
	if err != nil {
		return err
	}
	defer release()
	status, err := s.Status()
	for _, name := range status.Keyless {
		if err == nil {
			err = s.remove(name)
		}
	}
	return err
}

// EnvironmentKeys names the services whose usual variable holds a key that is
// not in use yet.
func (s *Service) EnvironmentKeys() map[string]string {
	out := map[string]string{}
	for _, name := range setupOrder {
		p, err := LoadPreset(name)
		if err != nil || p.KeyEnv == "" || os.Getenv(p.KeyEnv) == "" {
			continue
		}
		if ch, added := s.Added(name); !added || ch.KeyFile == "" && ch.KeyEnv == "" {
			out[name] = p.KeyEnv
		}
	}
	return out
}

// setup is what the console of a running local service may change.
type setup struct {
	service *Service
	changed func()
	check   func(context.Context, core.Channel, string) error
}

func (u setup) Services() ([]api.SetupService, error) {
	out := []api.SetupService{}
	for _, name := range setupOrder {
		p, err := LoadPreset(name)
		if err != nil {
			return nil, err
		}
		item := api.SetupService{Name: name, Title: p.Title, State: "off", NeedsNoKey: p.Keyless != nil, Operations: p.Channel.Operations, KeyURL: p.KeyURL}
		if p.Offer != nil {
			item.FreeEN, item.FreeZH, item.Card, item.BuyURL = p.Offer.EN, p.Offer.ZH, p.Offer.Card, p.Offer.BuyURL
		}
		if ch, added := u.service.Added(name); added {
			item.State = "key"
			if ch.KeyFile == "" && ch.KeyEnv == "" {
				item.State = "keyless"
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func setupPreset(name string) (Preset, error) {
	if !slices.Contains(setupOrder, name) {
		return Preset{}, core.E("not_found", "this service is not on the setup page; see soseek local --help")
	}
	return LoadPreset(name)
}

func (u setup) AddKey(ctx context.Context, name, key string) (api.SetupResult, error) {
	var result api.SetupResult
	p, err := setupPreset(name)
	if err != nil {
		return result, err
	}
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 16000 || strings.ContainsAny(key, "\r\n\x00") {
		return result, core.E("invalid_request", "the key must be one nonempty line")
	}
	o := AddOptions{Key: key}
	// The key of a proxy must not go to the service's usual address.
	if existing, added := u.service.Added(name); added && !existing.Keyless {
		o.About = existing.About
		if existing.BaseURL != p.Channel.BaseURL {
			o.BaseURL = existing.BaseURL
		}
	}
	ch, err := channel(p, o)
	if err != nil {
		return result, core.E("invalid_request", err.Error())
	}
	if err = u.check(ctx, ch, key); err != nil {
		var e *core.Error
		if !errors.As(err, &e) {
			return result, err
		}
		switch {
		case e.Code == "upstream_quota" || e.HTTPStatus == 402 || e.HTTPStatus == 429:
			result.UsedUp = true
		case e.HTTPStatus >= 400 && e.HTTPStatus < 500 && e.HTTPStatus != 408:
			// The request is known to be right, so the key is not.
			return result, core.E("key_refused", p.Title+" did not accept this key")
		default:
			return result, core.E("upstream_unavailable", p.Title+" could not be asked about this key; try again")
		}
	}
	if _, err = u.service.Add(p, o); err == nil {
		u.changed()
	}
	return result, err
}

func (u setup) UseWithoutKey(name string) error {
	p, err := setupPreset(name)
	if err != nil {
		return err
	}
	if p.Keyless == nil {
		return core.E("invalid_request", p.Title+" needs a key")
	}
	if _, err = u.service.Add(p, AddOptions{Keyless: true}); err == nil {
		u.changed()
	}
	return err
}

func (u setup) StopKeyless() error {
	err := u.service.StopKeyless()
	u.changed()
	return err
}

func (u setup) Remove(name string) error {
	if _, err := setupPreset(name); err != nil {
		return err
	}
	if _, added := u.service.Added(name); !added {
		return core.E("not_found", name+" has not been added")
	}
	err := u.service.Remove(name)
	if err == nil {
		u.changed()
	}
	return err
}

// checkKey makes one small real request, because a key can be accepted and
// still not be allowed to search. It uses one search of the user's allowance.
func checkKey(ctx context.Context, ch core.Channel, key string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	call := core.Call{Operation: "search", Query: "soseek", Limit: 1}
	if !slices.Contains(ch.Operations, "search") {
		call = core.Call{Operation: "read", URL: "https://example.com/"}
	}
	ch.KeyFile = "checked"
	_, err := provider.NewWithKeyResolver(func(core.Channel) (string, error) { return key, nil }).Call(ctx, ch, provider.StandardSearchCall(ch, call))
	return err
}
