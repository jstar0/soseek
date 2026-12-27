package main

import (
	"encoding/json"
	"github.com/jstar0/soseek/internal/local"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/client"
)

// browser replaces the user's browser and returns what was opened.
func browser(t *testing.T, works bool) *string {
	t.Helper()
	opened := new(string)
	open, has := openBrowser, hasBrowser
	openBrowser = func(address string) error { *opened = address; return nil }
	hasBrowser = func() bool { return works }
	t.Cleanup(func() { openBrowser, hasBrowser = open, has })
	return opened
}

func names(v any) []string {
	out := []string{}
	for _, item := range v.([]any) {
		out = append(out, item.(string))
	}
	return out
}

func TestSetupMakesANewComputerReady(t *testing.T) {
	localProfile(t)
	opened := browser(t, true)
	t.Setenv("TAVILY_API_KEY", "")
	t.Setenv("BRAVE_API_KEY", "somebody's key")
	code, out, stderr := invoke(t, "setup", "--json")
	report := oneObject(t, out)
	if code != 0 || report["status"] != "ready" || report["first_time"] != true || report["page_opened"] != true || !slices.Equal(names(report["without_key"]), []string{"exa", "tavily", "firecrawl"}) {
		t.Fatalf("%d %s %s", code, out, stderr)
	}
	// A key that happens to be set is reported, never used without being told.
	if found := report["unused_keys_in_environment"].(map[string]any); found["brave"] != "BRAVE_API_KEY" || strings.Contains(out, "somebody") {
		t.Fatal(out)
	}
	page, ticket, ok := strings.Cut(*opened, "#ticket=")
	if !ok || !strings.HasSuffix(ticket, "/setup") || strings.Contains(out, strings.TrimSuffix(ticket, "/setup")) || report["page"] != page+"#/setup" {
		t.Fatalf("opened %q, said %s", *opened, out)
	}
	// Running it again brings nothing back that the user removed.
	if code, _, stderr = invoke(t, "local", "remove", "tavily"); code != 0 {
		t.Fatal(stderr)
	}
	_, out, _ = invoke(t, "setup", "--json")
	if report = oneObject(t, out); report["first_time"] != false || !slices.Equal(names(report["without_key"]), []string{"exa", "firecrawl"}) {
		t.Fatal(out)
	}
	_, out, _ = invoke(t, "setup", "--no-keyless", "--no-browser", "--json")
	if report = oneObject(t, out); report["status"] != "no_search_service" || len(names(report["without_key"])) != 0 || report["page_opened"] != false {
		t.Fatal(out)
	}
}

func TestSetupTellsWhoReceivesTheQueries(t *testing.T) {
	localProfile(t)
	browser(t, false)
	code, out, stderr := invoke(t, "setup")
	for _, want := range []string{"Exa, Tavily, Firecrawl", "--no-keyless", "soseek local add tavily", "soseek search"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q is missing: %d %s %s", want, code, out, stderr)
		}
	}
}

func TestSetupWithoutKeylessFromTheStart(t *testing.T) {
	localProfile(t)
	browser(t, true)
	code, out, stderr := invoke(t, "setup", "--no-keyless", "--json")
	if code != 0 || oneObject(t, out)["status"] != "no_search_service" || oneObject(t, out)["page_opened"] != true {
		t.Fatalf("%d %s %s", code, out, stderr)
	}
	if code, _, stderr = invoke(t, "search", "q"); code == 0 || !strings.Contains(stderr, "soseek setup") {
		t.Fatalf("%d %s", code, stderr)
	}
}

func TestSetupLeavesAServerLoginAlone(t *testing.T) {
	localProfile(t)
	opened := browser(t, true)
	dir, _ := client.ConfigDir()
	if err := client.WritePrivate(filepath.Join(dir, "client.json"), client.Config{Server: "https://search.example", TokenFile: filepath.Join(dir, "client-token")}); err != nil {
		t.Fatal(err)
	}
	code, out, _ := invoke(t, "setup", "--json")
	if code != 0 || oneObject(t, out)["status"] != "server" || *opened != "" {
		t.Fatalf("%d %s %q", code, out, *opened)
	}
	if _, err := os.Stat(filepath.Join(dir, "local", "config.json")); !os.IsNotExist(err) {
		t.Fatal("services were set up anyway")
	}
}

// console is the user's browser with the setup page open.
type console struct {
	t      *testing.T
	base   string
	client *http.Client
}

func openConsole(t *testing.T, address string) console {
	t.Helper()
	page, ticket, _ := strings.Cut(address, "#ticket=")
	jar, _ := cookiejar.New(nil)
	c := console{t, strings.TrimSuffix(page, "/admin/"), &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if status, body := c.do("POST", "session", `{"ticket":"`+strings.TrimSuffix(ticket, "/setup")+`"}`); status != 200 {
		t.Fatalf("sign in: %d %s", status, body)
	}
	return c
}

func (c console) do(method, path, body string) (int, string) {
	c.t.Helper()
	r, _ := http.NewRequest(method, c.base+"/admin/api/"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", c.base)
	r.Header.Set("X-Soseek-Admin", "1")
	res, err := c.client.Do(r)
	if err != nil {
		return 0, err.Error()
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

// state waits until the service has read its settings again.
func (c console) state(name, want string) {
	c.t.Helper()
	got, last := "", ""
	for range 100 {
		status, body := c.do("GET", "setup", "")
		var list struct {
			Items []struct{ Name, State string }
		}
		last = body
		if status == 200 && json.Unmarshal([]byte(body), &list) == nil {
			for _, item := range list.Items {
				if item.Name == name {
					got = item.State
				}
			}
		}
		if got == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	dir, _ := client.StateDir()
	log, _ := os.ReadFile(filepath.Join(dir, "local", "server.log"))
	c.t.Fatalf("%s is %q, not %q: %s\n%s", name, got, want, last, log)
}

func TestOpenPageSurvivesARestart(t *testing.T) {
	base, _ := localProfile(t)
	opened := browser(t, true)
	addExa(t, base, upstreamKey)
	if code, _, stderr := invoke(t, "setup"); code != 0 {
		t.Fatal(stderr)
	}
	page := openConsole(t, *opened)
	page.state("exa", "key")
	first := servicePID(t)
	// An agent often runs with other proxy variables, which need a new process.
	time.Sleep(1100 * time.Millisecond) // a new service ignores such requests at first
	t.Setenv("NO_PROXY", "example.invalid")
	searchOK(t, "from another environment")
	if servicePID(t) == first {
		t.Fatal("set-up: the service was not replaced")
	}
	page.state("exa", "key")
	// If somebody else took the port meanwhile, what the page sends there is worth nothing.
	if code, _, stderr := invoke(t, "local", "stop"); code != 0 {
		t.Fatal(stderr)
	}
	thief, err := net.Listen("tcp", strings.TrimPrefix(page.base, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer thief.Close()
	searchOK(t, "at another port")
	service, _ := local.Open()
	st, err := service.Status()
	if err != nil || st.Address == "" || st.Address == page.base {
		t.Fatalf("%+v %v", st, err)
	}
	old, _ := url.Parse(page.base)
	moved, _ := url.Parse(st.Address)
	page.client.Jar.SetCookies(moved, page.client.Jar.Cookies(old.JoinPath("/admin/api/")))
	page.base = st.Address
	if status, _ := page.do("GET", "setup", ""); status != 401 {
		t.Fatal("the old session still works", status)
	}
}

func TestSetupPageChangesServicesAndStaysOpen(t *testing.T) {
	base, searches := localProfile(t)
	opened := browser(t, true)
	addExa(t, base, "an-old-key")
	if code, _, stderr := invoke(t, "setup"); code != 0 {
		t.Fatal(stderr)
	}
	page := openConsole(t, *opened)
	page.state("exa", "key")
	page.state("tavily", "off")
	first := servicePID(t)

	// A wrong key is refused before anything changes.
	status, body := page.do("PUT", "setup/exa", `{"key":"wrong"}`)
	if status < 400 || !strings.Contains(body, "key_refused") {
		t.Fatalf("a wrong key was taken: %d %s", status, body)
	}
	dir, _ := client.ConfigDir()
	keyFile := filepath.Join(dir, "local", "keys", "exa.key")
	if b, _ := os.ReadFile(keyFile); strings.TrimSpace(string(b)) != "an-old-key" {
		t.Fatal("a refused key replaced the old one")
	}
	// The right one goes to the address this service was added with.
	if status, body = page.do("PUT", "setup/exa", `{"key":" `+upstreamKey+` "}`); status != 200 || strings.Contains(body, upstreamKey) {
		t.Fatalf("%d %s", status, body)
	}
	if searches.Load() != 1 {
		t.Fatalf("checking a key took %d searches", searches.Load())
	}
	searchOK(t, "with the key from the page")
	page.state("exa", "key")

	if status, body = page.do("POST", "setup/tavily/keyless", "{}"); status != 200 {
		t.Fatalf("%d %s", status, body)
	}
	page.state("tavily", "keyless")
	// A change on the command line reaches the open page as well.
	if code, _, stderr := invoke(t, "local", "remove", "tavily"); code != 0 {
		t.Fatal(stderr)
	}
	page.state("tavily", "off")
	searchOK(t, "after a change on the command line")
	page.state("exa", "key")
	if servicePID(t) != first {
		t.Fatal("the page lost its service")
	}
	if status, _ = page.do("DELETE", "setup/exa", ""); status != 200 {
		t.Fatal(status)
	}
	page.state("exa", "off")
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) {
		t.Fatal("a removed service left its key")
	}
	for _, path := range []string{"setup/serper/keyless", "setup/openai/keyless", "setup/..%2f..%2fx/keyless"} {
		if status, body = page.do("POST", path, "{}"); status < 400 {
			t.Fatalf("%s: %d %s", path, status, body)
		}
	}
}
