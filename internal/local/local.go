// Package local runs the soseek service on the user's own computer. It starts
// the same server a deployment uses, on a loopback address, when a command needs
// it, and lets it exit when it has been idle. There is no second code path that
// talks to upstream providers from the CLI.
package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/credentials"
	"github.com/jstar0/soseek/internal/provider"
)

// IdleTimeout keeps follow-up commands fast without leaving a process behind.
const IdleTimeout = 10 * time.Minute

const defaultDailyMicros = 5_000_000

// Planner input is limited to 128,000 bytes, which is at most about this many
// tokens for the languages soseek is used with.
const plannerInputTokens = 48_000

// ErrNotConfigured means no service has been added yet.
var ErrNotConfigured = errors.New("no search service has been added; run: soseek local add exa")

type Service struct {
	configDir, stateDir string
	// Command starts the background service. Tests replace it.
	Command []string
	Idle    time.Duration
}

func Open() (*Service, error) {
	if !supported {
		return nil, errors.New("local mode is not available on this system; connect to a server with soseek auth login")
	}
	configDir, err := client.ConfigDir()
	if err != nil {
		return nil, err
	}
	stateDir, err := client.StateDir()
	if err != nil {
		return nil, err
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	// One program reached through a link and directly is the same program.
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	return &Service{configDir: filepath.Join(configDir, "local"), stateDir: filepath.Join(stateDir, "local"), Command: []string{executable, "local", "serve"}, Idle: IdleTimeout}, nil
}

func (s *Service) ConfigPath() string { return filepath.Join(s.configDir, "config.json") }
func (s *Service) LogPath() string    { return filepath.Join(s.stateDir, "server.log") }
func (s *Service) tokenPath() string  { return filepath.Join(s.stateDir, "token") }
func (s *Service) statePath() string  { return filepath.Join(s.stateDir, "server.json") }
func (s *Service) lockPath() string   { return filepath.Join(s.stateDir, "server.lock") }
func (s *Service) keyFile(name string) string {
	return filepath.Join("keys", name+".key") // relative to the configuration
}

// read returns the stored configuration as written, without resolving paths.
func (s *Service) read() (core.Config, error) {
	var c core.Config
	b, err := os.ReadFile(s.ConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return c, ErrNotConfigured
	}
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s is not valid JSON: %w", s.ConfigPath(), err)
	}
	return c, nil
}

func (s *Service) write(c core.Config) error {
	c.SearchOrder = configuredOrder(c, c.SearchOrder, "search")
	c.ReadOrder = configuredOrder(c, c.ReadOrder, "read")
	// Any other model that has been added takes over when the first one fails.
	c.PlannerFallbacks = nil
	for _, ch := range c.Channels {
		if ch.ID != c.PlannerChannel && c.PlannerChannel != "" && provider.CanPlan(ch.Provider) && ch.Model != "" && !ch.Disabled {
			c.PlannerFallbacks = append(c.PlannerFallbacks, ch.ID)
		}
	}
	config.Defaults(&c)
	if err := config.Validate(c); err != nil {
		return err
	}
	return client.WritePrivate(s.ConfigPath(), c)
}

// configuredOrder keeps the user's order, drops removed services and appends new
// ones, so the first service added stays the default.
func configuredOrder(c core.Config, order []string, operation string) []string {
	out := []string{}
	add := func(name string) {
		for _, existing := range out {
			if existing == name {
				return
			}
		}
		for _, ch := range c.Channels {
			if ch.Provider == name && !ch.Disabled && ch.CostBounds[operation] > 0 {
				out = append(out, name)
				return
			}
		}
	}
	for _, name := range order {
		add(name)
	}
	for _, ch := range c.Channels {
		add(ch.Provider)
	}
	return out
}

type AddOptions struct {
	BaseURL, Model, Key string
	Prices              *core.Prices
}

// Add stores a service and its key. The running service, if any, picks the
// change up before the next command.
func (s *Service) Add(p Preset, o AddOptions) (core.Channel, error) {
	ch := p.Channel
	if o.BaseURL != "" {
		ch.BaseURL = strings.TrimRight(o.BaseURL, "/")
	}
	if ch.BaseURL == "" {
		return ch, fmt.Errorf("%s needs --base-url with the address of your instance", p.Title)
	}
	if o.Model != "" {
		ch.Model = o.Model
	}
	if p.IsModel() && ch.Model == "" {
		return ch, fmt.Errorf("%s needs --model NAME", p.Title)
	}
	if !p.IsModel() && (o.Model != "" || o.Prices != nil) {
		return ch, fmt.Errorf("--model and prices apply only to a research model")
	}
	if o.Prices != nil {
		ch.Prices = o.Prices
		ceiling := int64(math.Ceil(plannerInputTokens*o.Prices.InputPerMillion + float64(outputLimit(ch))*o.Prices.OutputPerMillion))
		ch.CostBounds["planner"] = max(ceiling, 1)
	} else if p.IsModel() && o.Key == "" {
		ch.CostBounds["planner"] = 1 // a model on this computer is not billed
	}
	c, err := s.read()
	if err != nil && !errors.Is(err, ErrNotConfigured) {
		return ch, err
	}
	if errors.Is(err, ErrNotConfigured) {
		c = core.Config{Listen: "127.0.0.1:0", Database: filepath.Join(s.stateDir, "soseek.db"), ArtifactDir: filepath.Join(s.stateDir, "artifacts"), Limits: core.Limits{DailyMicros: defaultDailyMicros, MaxDeadline: 300}}
		config.Defaults(&c)
		c.SearchOrder, c.ReadOrder = nil, nil
	}
	if o.Key != "" {
		ch.KeyFile = s.keyFile(p.Name)
	}
	replaced := false
	for i := range c.Channels {
		if c.Channels[i].ID == ch.ID {
			c.Channels[i], replaced = ch, true
		}
	}
	if !replaced {
		c.Channels = append(c.Channels, ch)
	}
	if p.IsModel() {
		c.PlannerChannel = ch.ID
		c.Limits = runLimits(c.Limits, c.Limits.DailyMicros, ch.CostBounds["planner"])
	}
	// Validate before the key is written, so a rejected change leaves no secret.
	probe := c
	config.Defaults(&probe)
	if err = config.Validate(probe); err != nil {
		return ch, err
	}
	keyPath := filepath.Join(s.configDir, s.keyFile(p.Name))
	if o.Key != "" {
		if err = client.WriteSecret(keyPath, []byte(o.Key+"\n")); err != nil {
			return ch, err
		}
	} else if err = os.Remove(keyPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return ch, err
	}
	if err = s.dropOverride(c, ch); err != nil {
		return ch, err
	}
	return ch, s.write(c)
}

func outputLimit(ch core.Channel) int {
	if ch.MaxOutputTokens > 0 {
		return ch.MaxOutputTokens
	}
	return 4096
}

// Remove forgets a service and deletes the key file soseek created for it.
func (s *Service) Remove(name string) error {
	c, err := s.read()
	if err != nil {
		return err
	}
	kept := []core.Channel{}
	for _, ch := range c.Channels {
		if ch.ID != name {
			kept = append(kept, ch)
		} else if err = s.dropOverride(c, ch); err != nil {
			return err
		}
	}
	if len(kept) == len(c.Channels) {
		return fmt.Errorf("%s has not been added", name)
	}
	c.Channels = kept
	if c.PlannerChannel == name {
		c.PlannerChannel = ""
		for _, ch := range kept {
			if provider.CanPlan(ch.Provider) && ch.Model != "" {
				c.PlannerChannel = ch.ID
			}
		}
	}
	if err = s.write(c); err != nil {
		return err
	}
	if !provider.ValidName(name) {
		return nil
	}
	if err = os.Remove(filepath.Join(s.configDir, s.keyFile(name))); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// SetDailyLimit caps spending across all commands on this computer per UTC day.
func (s *Service) SetDailyLimit(micros int64) error {
	c, err := s.read()
	if err != nil {
		return err
	}
	planner := int64(0)
	for _, ch := range c.Channels {
		if ch.ID == c.PlannerChannel {
			planner = ch.CostBounds["planner"]
		}
	}
	c.Limits = runLimits(c.Limits, micros, planner)
	return s.write(c)
}

const usualRunMicros = 1_000_000

// runLimits fits the per-task budget under the daily limit. A budget cut down by
// an earlier, lower daily limit grows back. One the user lowered by hand stays,
// unless the model could not even plan once and write an answer with it.
func runLimits(l core.Limits, daily, planner int64) core.Limits {
	clamped := l.DailyMicros > 0 && l.DefaultRunMicros == l.DailyMicros
	before := l.DefaultRunMicros
	usual := max(usualRunMicros, 4*planner) // several rounds and the answer
	if clamped || l.DefaultRunMicros >= usualRunMicros {
		l.DefaultRunMicros = max(l.DefaultRunMicros, usual)
	}
	l.DefaultRunMicros = max(l.DefaultRunMicros, 2*planner)
	if l.DefaultRunMicros > before {
		l.MaxRunMicros = max(l.MaxRunMicros, 2*l.DefaultRunMicros)
	}
	l.MaxRunMicros = max(l.MaxRunMicros, l.DefaultRunMicros)
	l.DailyMicros = daily
	if daily > 0 {
		l.DefaultRunMicros = min(l.DefaultRunMicros, daily)
		l.MaxRunMicros = min(l.MaxRunMicros, daily)
	}
	return l
}

// Added returns a service that is already set up.
func (s *Service) Added(name string) (core.Channel, bool) {
	c, _ := s.read()
	for _, ch := range c.Channels {
		if ch.ID == name {
			return ch, true
		}
	}
	return core.Channel{}, false
}

// dropOverride forgets a key set on the admin page, which would otherwise win.
func (s *Service) dropOverride(c core.Config, ch core.Channel) error {
	if ch.KeyFile == "" {
		return nil
	}
	if !filepath.IsAbs(ch.KeyFile) {
		ch.KeyFile = filepath.Join(s.configDir, ch.KeyFile)
	}
	return credentials.DropOverride(c.Database, ch)
}

type Status struct {
	Configured    bool     `json:"configured"`
	Running       bool     `json:"running"`
	Address       string   `json:"address,omitempty"`
	Search        []string `json:"search"`
	Read          []string `json:"read"`
	ResearchModel string   `json:"research_model,omitempty"`
	DailyLimitUSD string   `json:"daily_limit_usd,omitempty"`
	Config        string   `json:"config"`
	Log           string   `json:"log"`
}

func (s *Service) Status() (Status, error) {
	out := Status{Config: s.ConfigPath(), Log: s.LogPath(), Search: []string{}, Read: []string{}}
	c, err := s.read()
	if errors.Is(err, ErrNotConfigured) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Configured = len(c.Channels) > 0
	out.Search = configuredOrder(c, c.SearchOrder, "search")
	out.Read = configuredOrder(c, c.ReadOrder, "read")
	for _, ch := range c.Channels {
		if ch.ID == c.PlannerChannel {
			out.ResearchModel = ch.Provider + " " + ch.Model
		}
	}
	for _, id := range c.PlannerFallbacks {
		out.ResearchModel += ", then " + id
	}
	if c.Limits.DailyMicros > 0 {
		out.DailyLimitUSD = core.USD(c.Limits.DailyMicros)
	}
	if state, ok := s.running(); ok {
		out.Running, out.Address = true, "http://"+state.Address
	}
	return out, nil
}

// Loopback reports whether a base URL points at this computer.
func Loopback(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
}
