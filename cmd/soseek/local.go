package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/local"
	"golang.org/x/term"
)

const localUsage = `soseek local — Run soseek on this computer with your own keys.

  soseek setup                Start without a key, and add keys in a browser
  soseek local add NAME       Add a search service or research model
  soseek local                Show what is set up
  soseek local remove NAME    Forget a service and delete its saved key
  soseek local limit USD      Daily spending limit (default 5)
  soseek local off            Go back to the server you logged in to
  soseek local on             Use this computer again
  soseek local stop           Stop the background service now
  soseek open                 See tasks, spending, and services in a browser

The service starts when a command needs it and exits after 10 idle minutes.

Search:    exa, tavily, firecrawl, serper, brave, searxng (your own instance)
Read:      exa, tavily, firecrawl, jina
Research:  grok, openai (any OpenAI-compatible endpoint)

  soseek local add exa
  soseek local add searxng --base-url http://127.0.0.1:8888
  soseek local add --from wiki.json --about "our team handbook"
  soseek local add openai --model NAME --base-url https://openrouter.ai/api/v1

Options for add:
  --key-file FILE | --key-stdin | --key-env NAME
                       Read the key from a private file, a pipe, or a variable.
                       Otherwise the usual variable (such as EXA_API_KEY) is
                       used, or you are asked for it.
  --keyless            Use the service without a key (exa, tavily, firecrawl)
  --base-url URL       Address of the service
  --model NAME         Model for research
  --price-in USD       Model price per million input tokens
  --price-out USD      Model price per million output tokens
  --from FILE          Describe another JSON search service; see docs/PROVIDERS.md
`

func (a *app) localCommand(ctx context.Context, args []string) (int, error) {
	command := "status"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}
	if command == "help" || (len(args) > 0 && (args[0] == "--help" || args[0] == "-h")) {
		fmt.Fprint(a.out, localUsage)
		return 0, nil
	}
	fs := a.flagset("local " + command)
	fs.BoolVar(&a.json, "json", a.json, "output one JSON object")
	add := addFlags{}
	if command == "add" {
		fs.StringVar(&add.keyFile, "key-file", "", "read the key from a private file")
		fs.StringVar(&add.keyEnv, "key-env", "", "read the key from this environment variable")
		fs.BoolVar(&add.keyStdin, "key-stdin", false, "read the key from stdin")
		fs.BoolVar(&add.keyless, "keyless", false, "use the service without a key")
		fs.StringVar(&add.baseURL, "base-url", "", "address of the service")
		fs.StringVar(&add.model, "model", "", "model for research")
		fs.StringVar(&add.priceIn, "price-in", "", "model price in USD per million input tokens")
		fs.StringVar(&add.priceOut, "price-out", "", "model price in USD per million output tokens")
		fs.StringVar(&add.from, "from", "", "file describing another JSON search service")
		fs.StringVar(&add.about, "about", "", "what this service searches, for your agent, such as \"our team handbook\"")
	}
	if err := parseFlags(fs, args); err != nil {
		return 2, err
	}
	service, err := local.Open()
	if err != nil {
		return 4, err
	}
	want := map[string]int{"add": 1, "remove": 1, "limit": 1}[command]
	if command == "add" && add.from != "" {
		want = 0
	}
	if fs.NArg() != want {
		return 2, inputError("run soseek local --help for usage")
	}
	switch command {
	case "status":
		return a.localStatus(ctx, service)
	case "add":
		return a.localAdd(service, fs.Arg(0), add)
	case "remove":
		removed, _ := service.Added(fs.Arg(0))
		if err = service.Remove(fs.Arg(0)); err != nil {
			return 4, err
		}
		what := "Removed " + fs.Arg(0)
		if removed.KeyFile != "" {
			what += " and its saved key"
		}
		return 0, a.print(map[string]any{"status": "removed", "name": fs.Arg(0)}, what+".")
	case "limit":
		micros, err := core.ParseUSD(fs.Arg(0))
		if err != nil || micros <= 0 {
			return 2, inputError("the daily limit must be a positive USD amount, such as 5 or 2.50")
		}
		if err = service.SetDailyLimit(micros); err != nil {
			return 4, err
		}
		return 0, a.print(map[string]any{"status": "updated", "daily_limit_usd": core.USD(micros)}, "Daily limit: $"+dollars(micros))
	case "on":
		status, err := service.Status()
		if err != nil {
			return 4, err
		}
		if !status.Configured {
			return 4, local.ErrNotConfigured
		}
		if err = client.SetLocal(true); err != nil {
			return 4, err
		}
		return 0, a.print(map[string]any{"status": "local"}, "Commands now run on this computer.")
	case "off":
		cfg, err := client.Saved()
		if err != nil {
			return 4, err
		}
		if cfg.Server == "" {
			return 4, errors.New("no server login is saved; run soseek auth login --server URL first")
		}
		if err = client.SetLocal(false); err != nil {
			return 4, err
		}
		return 0, a.print(map[string]any{"status": "server", "server": cfg.Server}, "Commands now use "+cfg.Server+".")
	case "stop":
		stopped, err := service.Stop(ctx)
		if err != nil {
			return 4, err
		}
		message := "The local service was not running."
		if stopped {
			message = "Stopped the local service. It starts again when needed."
		}
		return 0, a.print(map[string]any{"status": "stopped", "was_running": stopped}, message)
	case "serve":
		return 0, service.Serve(ctx)
	default:
		return 2, inputError("unknown local command; run soseek local --help")
	}
}

type addFlags struct {
	keyFile, keyEnv, baseURL, model, priceIn, priceOut, from, about string
	keyStdin, keyless                                               bool
}

func (a *app) localAdd(service *local.Service, name string, f addFlags) (int, error) {
	var preset local.Preset
	var err error
	if f.from != "" {
		preset, err = local.ReadPreset(f.from)
	} else {
		preset, err = local.LoadPreset(name)
	}
	if err != nil {
		return 2, inputError(err.Error())
	}
	// Adding a service again usually replaces its key. Keep where it points, so
	// the key of a proxy or another account never goes to the usual address.
	existing, added := service.Added(preset.Name)
	if added && f.from == "" {
		if f.baseURL == "" && !f.keyless && !existing.Keyless && existing.BaseURL != preset.Channel.BaseURL {
			f.baseURL = existing.BaseURL
		}
		if f.model == "" {
			f.model = existing.Model
		}
		if f.about == "" {
			f.about = existing.About
		}
	}
	o := local.AddOptions{BaseURL: f.baseURL, Model: f.model, About: f.about}
	if f.priceIn != "" || f.priceOut != "" {
		in, errIn := strconv.ParseFloat(f.priceIn, 64)
		out, errOut := strconv.ParseFloat(f.priceOut, 64)
		if errIn != nil || errOut != nil || !(in >= 0 && in < 10000) || !(out >= 0 && out < 10000) {
			return 2, inputError("--price-in and --price-out are both needed, in USD per million tokens")
		}
		o.Prices = &core.Prices{InputPerMillion: in, OutputPerMillion: out}
	} else if added && preset.IsModel() && existing.Model == f.model {
		o.Prices = existing.Prices
	}
	// Ask for the key last, after everything that can be wrong without it.
	if preset.IsModel() && f.model == "" {
		return 2, inputError(preset.Title + " needs --model NAME")
	}
	if preset.Channel.BaseURL == "" && f.baseURL == "" {
		return 2, inputError(preset.Title + " needs --base-url with the address of your instance")
	}
	var key, source string
	if f.keyless {
		if preset.Keyless == nil {
			return 2, inputError(preset.Title + " cannot be used without a key")
		}
		if f.keyFile != "" || f.keyEnv != "" || f.keyStdin || f.baseURL != "" {
			return 2, inputError("--keyless takes neither a key nor another address")
		}
		source, o.Keyless = " without a key", true
	} else if key, source, err = a.localKey(preset, f); err != nil {
		return 2, err
	}
	a.secret = key
	o.Key = key
	ch, err := service.Add(preset, o)
	if err != nil {
		return 4, err
	}
	cfg, err := client.Saved()
	if err != nil {
		return 4, err
	}
	active := cfg.Local
	if !active && cfg.Server == "" {
		if err = client.SetLocal(true); err != nil {
			return 4, err
		}
		active = true
	}
	message := "Added " + preset.Title
	if ch.Model != "" {
		message += " (" + ch.Model + ")"
	}
	message += source + "."
	if preset.Note != "" {
		message += "\n" + preset.Note
	}
	if f.from != "" && ch.About == "" && ch.CostBounds["search"] > 0 {
		message += "\nDoes it search something other than the public web? Add it again with --about \"what it searches\", so your agent knows when to use it."
	}
	next := `soseek search "your question"`
	if preset.IsModel() {
		next = `soseek answer "your question"`
	} else if ch.CostBounds["search"] == 0 {
		next = "soseek read https://example.com"
	}
	if status, err := service.Status(); err == nil && ch.CostBounds["search"] > 0 && len(status.Search) > 1 && !ch.Keyless {
		next += " --providers all"
	}
	if active {
		message += "\nTry: " + next
	} else {
		message += "\nYou are logged in to " + cfg.Server + ", so commands still go there. To use this computer: soseek local on"
	}
	return 0, a.print(map[string]any{"status": "added", "name": preset.Name, "model": ch.Model, "active": active, "next": next}, message)
}

// localKey finds the key without ever taking it as an argument, where shell
// history and process listings would keep it.
func (a *app) localKey(p local.Preset, f addFlags) (key, source string, err error) {
	given := 0
	for _, set := range []bool{f.keyFile != "", f.keyEnv != "", f.keyStdin} {
		if set {
			given++
		}
	}
	if given > 1 {
		return "", "", inputError("use only one of --key-file, --key-env and --key-stdin")
	}
	base := f.baseURL
	if base == "" {
		base = p.Channel.BaseURL
	}
	var raw []byte
	switch {
	case f.keyFile != "":
		if raw, err = client.ReadPrivate(f.keyFile); err != nil {
			return "", "", inputError(err.Error())
		}
	case f.keyStdin:
		if raw, err = io.ReadAll(io.LimitReader(a.in, 16385)); err != nil {
			return "", "", inputError(err.Error())
		}
	case f.keyEnv != "":
		raw, source = []byte(os.Getenv(f.keyEnv)), " with the key from "+f.keyEnv
		if len(raw) == 0 {
			return "", "", inputError(f.keyEnv + " is not set")
		}
	case p.Key == "none":
		return "", "", nil
	// A different address means a different account. The usual variable holds
	// the key of the usual service, which must not be sent somewhere else.
	case p.KeyEnv != "" && os.Getenv(p.KeyEnv) != "" && f.baseURL == "":
		raw, source = []byte(os.Getenv(p.KeyEnv)), " with the key from "+p.KeyEnv
	case p.Key == "optional" || (p.IsModel() && local.Loopback(base)):
		return "", " without a key", nil
	default:
		file, ok := a.in.(*os.File)
		if !ok || !term.IsTerminal(int(file.Fd())) {
			hint := "use --key-file, --key-env or --key-stdin"
			if p.KeyEnv != "" && f.baseURL == "" {
				hint = "set " + p.KeyEnv + ", or " + hint
			}
			if p.KeyURL != "" && f.baseURL == "" {
				hint += ". Create one at " + p.KeyURL
			}
			if p.Keyless != nil && f.baseURL == "" {
				hint += ", or use it without one: --keyless"
			}
			return "", "", inputError(p.Title + " needs a key: " + hint)
		}
		if p.KeyURL != "" && f.baseURL == "" {
			fmt.Fprintln(a.err, "Create a key at", p.KeyURL)
		}
		fmt.Fprint(a.err, p.Title+" key (hidden): ")
		raw, err = term.ReadPassword(int(file.Fd()))
		fmt.Fprintln(a.err)
		if err != nil {
			return "", "", err
		}
	}
	key = strings.TrimSpace(string(raw))
	if key == "" || len(key) > 16000 || strings.ContainsAny(key, "\r\n\x00") {
		return "", "", inputError("the key must be one nonempty line")
	}
	return key, source, nil
}

func (a *app) localStatus(ctx context.Context, service *local.Service) (int, error) {
	status, err := service.Status()
	if err != nil {
		return 4, err
	}
	cfg, err := client.LoadConfig()
	if err != nil {
		return 4, err
	}
	if a.json {
		return 0, a.emit(map[string]any{"active": cfg.Local, "local": status})
	}
	if !status.Configured {
		fmt.Fprint(a.out, "Nothing is set up on this computer yet.\n\n  soseek setup\n\nOne service at a time: soseek local --help\n")
		return 0, nil
	}
	list := func(names []string, missing string) string {
		if len(names) == 0 {
			return missing
		}
		return strings.Join(names, ", ")
	}
	if len(status.Keyless) > 0 {
		defer fmt.Fprintf(a.out, "\nUsed without a key: %s. Each limits this; add your own keys with: soseek setup\n", strings.Join(status.Keyless, ", "))
	}
	serviceState := "starts when needed"
	if status.Running {
		serviceState = "running, exits after 10 idle minutes"
	}
	model := status.ResearchModel
	if model == "" {
		model = "none — soseek local add openai --model NAME"
	}
	limit := "none"
	if micros, err := core.ParseUSD(status.DailyLimitUSD); err == nil && micros > 0 {
		limit = "$" + dollars(micros)
	}
	fmt.Fprintf(a.out, "Search:       %s\nRead:         %s\nResearch:     %s\nDaily limit:  %s\nService:      %s\nSettings:     %s\n",
		list(status.Search, "none — soseek setup"), list(status.Read, "none — soseek local add jina"), model, limit, serviceState, status.Config)
	if !cfg.Local && cfg.Server != "" {
		fmt.Fprintf(a.out, "\nCommands currently use %s. To use this computer: soseek local on\n", cfg.Server)
	}
	return 0, nil
}

func dollars(micros int64) string {
	text := strings.TrimRight(core.USD(micros), "0")
	whole, cents, _ := strings.Cut(text, ".")
	for len(cents) < 2 {
		cents += "0"
	}
	return whole + "." + cents
}

func (a *app) connectLocal(ctx context.Context) (*client.Client, error) {
	service, err := local.Open()
	if err != nil {
		return nil, &commandError{code: 4, message: err.Error()}
	}
	c, stale, err := service.Client(ctx)
	if err != nil {
		return nil, &commandError{code: 4, message: err.Error()}
	}
	a.local, a.secret = true, c.Token
	a.localService = service
	if stale {
		a.diagnostic("The local service is still working on another task, so changed settings apply after it finishes.")
	}
	return c, nil
}

func errorDetail(err error) core.Error {
	var ae *client.APIError
	if errors.As(err, &ae) {
		return ae.Detail
	}
	return core.Error{}
}

// localHint names the command that fixes a setup problem. Only the owner of the
// service can act on it, so a remote service never triggers it.
func (a *app) localHint(code string, provider ...string) {
	if !a.local {
		return
	}
	switch code {
	case "no_available_channel":
		if status, err := a.localService.Status(); err == nil && len(status.Search) == 0 {
			a.diagnostic("No search service is set up. Add one with: soseek setup")
		}
	case "planner_unavailable":
		a.diagnostic("Research needs a model: soseek local add openai --model NAME. Without one, add --mode pipeline to collect pages only.")
	case "upstream_rate_limited", "upstream_forbidden", "quota_cooling_down":
		if a.keylessLimit(provider) {
			return
		}
	}
	switch code {
	case "upstream_authentication":
		if len(provider) > 0 {
			a.diagnostic(provider[0] + " needs a valid key. Set it with: soseek local add " + provider[0])
		}
	case "upstream_forbidden", "upstream_invalid_request":
		if len(provider) > 0 {
			if preset, err := local.LoadPreset(provider[0]); err == nil && preset.Note != "" {
				a.diagnostic(preset.Note)
			}
		}
	case "budget_exceeded", "budget_exhausted":
		a.diagnostic("This may be your daily limit. See soseek usage, and change it with: soseek local limit USD")
	}
}

// keylessLimit says once what to do when a service used without a key refuses.
func (a *app) keylessLimit(provider []string) bool {
	if len(provider) == 0 || a.localService == nil {
		return false
	}
	ch, _ := a.localService.Added(provider[0])
	if ch.Keyless && !a.keylessTold {
		a.keylessTold = true
		a.diagnostic("Use without a key is limited. For more, add your own keys, many of them free: soseek setup")
	}
	return ch.Keyless
}
