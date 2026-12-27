package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/local"
)

const setupUsage = `Usage: soseek setup [--no-browser] [--no-keyless] [--json]

Set up search on this computer and open the settings page.

The first time you run this command, soseek enables Exa, Tavily,
and Firecrawl without API keys. Each provider receives the queries
and page URLs it handles. Usage is limited by IP address.

Run it again to manage your providers and API keys.
Your existing settings are kept unless you choose to change them.

Options:
  --no-browser   Set up search without opening a browser
  --no-keyless   Disable access to providers used without API keys
  --json         Print the setup status as JSON
`

// hasBrowser tells whether opening a page here would reach the user's screen.
var hasBrowser = func() bool {
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return false
	}
	return runtime.GOOS == "darwin" || runtime.GOOS == "windows" || os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

func (a *app) setup(ctx context.Context, args []string) (int, error) {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		fmt.Fprint(a.out, setupUsage)
		return 0, nil
	}
	fs := a.flagset("setup")
	fs.BoolVar(&a.json, "json", a.json, "output one JSON object")
	noBrowser := fs.Bool("no-browser", false, "do not open the page")
	noKeyless := fs.Bool("no-keyless", false, "stop using services without a key")
	if err := parseFlags(fs, args); err != nil {
		return 2, err
	}
	if fs.NArg() != 0 {
		return 2, inputError("run soseek setup --help for usage")
	}
	saved, err := client.LoadConfig()
	if err != nil {
		return 3, err
	}
	if !saved.Local && saved.Server != "" {
		return 0, a.print(map[string]any{"status": "server", "server": saved.Server},
			"soseek is connected to "+saved.Server+". Your server manages search providers.\nNo local settings were changed.\n\nTo use local providers instead, see soseek local --help.")
	}
	service, err := local.Open()
	if err != nil {
		return 4, err
	}
	first := !service.Configured()
	if err = service.Prepare(!*noKeyless); err == nil && *noKeyless {
		err = service.StopKeyless()
	}
	if err == nil && !saved.Local {
		err = client.SetLocal(true)
	}
	if err != nil {
		return 4, err
	}
	status, err := service.Status()
	if err != nil {
		return 4, err
	}
	opened, page := false, ""
	if !*noBrowser && hasBrowser() {
		c, err := a.connect(ctx)
		if err != nil {
			return errorCode(err), err
		}
		address, base, err := a.consoleLink(ctx, c)
		if err != nil {
			return errorCode(err), err
		}
		page = base + "/admin/#/setup"
		opened = openBrowser(address+"/setup") == nil
	}
	return 0, a.setupReport(service, status, first, opened, page, *noBrowser)
}

func (a *app) setupReport(service *local.Service, status local.Status, first, opened bool, page string, quiet bool) error {
	found := service.EnvironmentKeys()
	withKey := slices.DeleteFunc(union(status.Search, status.Read), func(name string) bool {
		return slices.Contains(status.Keyless, name) || slices.Contains(status.Open, name)
	})
	state := "ready"
	if len(status.Search) == 0 {
		state = "no_search_service"
	}
	if a.json {
		out := map[string]any{"status": state, "first_time": first, "without_key": emptyList(status.Keyless), "with_key": emptyList(withKey), "page_opened": opened}
		if len(status.Open) > 0 {
			out["no_key_needed"] = status.Open
		}
		if opened {
			out["page"] = page
		}
		if len(found) > 0 {
			out["unused_keys_in_environment"] = found
		}
		return a.emit(out)
	}
	var b strings.Builder
	switch {
	case state != "ready":
		b.WriteString("No search provider is enabled. Enable one in settings to start searching.\n")
	case len(status.Keyless) > 0 && len(withKey) == 0:
		b.WriteString("Search is set up. You can try it without an API key.\n")
	default:
		b.WriteString("Search is set up.\n")
	}
	b.WriteString("\n")
	if len(withKey) > 0 {
		fmt.Fprintf(&b, "With your own key: %s\n", titles(withKey))
	}
	if len(status.Open) > 0 {
		fmt.Fprintf(&b, "No key needed: %s\n", titles(status.Open))
	}
	if len(status.Keyless) > 0 {
		fmt.Fprintf(&b, "Keyless: %s\n\n", titles(status.Keyless))
		if len(withKey) > 0 {
			b.WriteString("soseek tries providers with your own keys first.\n\n")
		}
		b.WriteString("Each provider receives the search queries and page URLs it handles.\nUsage without a key is limited by IP address. If one provider declines a\nrequest, soseek tries the next.\n\n")
		if len(status.Open) > 0 {
			b.WriteString("To disable the providers listed under Keyless, run soseek setup --no-keyless.\n")
		} else {
			b.WriteString("To turn off keyless access, run soseek setup --no-keyless.\n")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		fmt.Fprintf(&b, "\nFound %s in your environment. Run soseek local add %s to use it.\n", found[name], name)
	}
	switch {
	case opened:
		b.WriteString("\nSearch settings opened in your browser.")
		if state == "ready" && len(withKey) == 0 {
			b.WriteString(" Adding a key is optional.")
		}
		b.WriteString("\n")
	case quiet:
		b.WriteString("\nTo add or manage API keys, run soseek setup.\n")
	default:
		b.WriteString("\nCouldn't open a browser here. You can add a key in your terminal instead. For example:\n  soseek local add tavily\n")
	}
	if state == "ready" {
		b.WriteString("\nTry a search:\n  soseek search \"why are there two high tides a day\"\n")
	}
	_, err := fmt.Fprint(a.out, b.String())
	return err
}

func emptyList(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

func union(lists ...[]string) []string {
	out := []string{}
	for _, list := range lists {
		for _, name := range list {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

func titles(names []string) string {
	out := []string{}
	for _, name := range names {
		if p, err := local.LoadPreset(name); err == nil {
			name = p.Title
		}
		out = append(out, name)
	}
	return strings.Join(out, ", ")
}

// consoleLink returns a link that signs a browser in once, and where it leads.
func (a *app) consoleLink(ctx context.Context, c *client.Client) (link, base string, err error) {
	var issued struct {
		Ticket string `json:"ticket"`
	}
	if err = c.Do(ctx, "POST", "/v1/console-ticket", nil, &issued, nil); err != nil {
		var api *client.APIError
		if errors.As(err, &api) && api.Status == 404 {
			return "", "", errors.New("this server is too old for soseek open; sign in at " + c.BaseURL + "/admin/")
		}
		return "", "", err
	}
	base = c.BaseURL
	if a.local {
		status, err := a.localService.Status()
		if err != nil {
			return "", "", err
		}
		base = status.Address
	}
	return base + "/admin/#ticket=" + issued.Ticket, base, nil
}
