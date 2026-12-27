package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/local"
)

// The CLI starts its own program as the background service, which in a test is
// the test binary.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "local" && os.Args[2] == "serve" {
		main()
		return
	}
	os.Exit(m.Run())
}

const upstreamKey = "upstream-secret-key"

func localProfile(t *testing.T) (upstream string, searches *atomic.Int32) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, name := range []string{"SOSEEK_URL", "SOSEEK_TOKEN_FILE", "SOSEEK_CONNECTION", "EXA_API_KEY"} {
		t.Setenv(name, "")
	}
	searches = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != upstreamKey {
			w.WriteHeader(401)
			return
		}
		searches.Add(1)
		fmt.Fprint(w, `{"results":[{"url":"https://go.dev/","title":"Go","highlights":["text"]}],"costDollars":{"total":0.007}}`)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { invoke(t, "local", "stop") })
	return server.URL, searches
}

func addExa(t *testing.T, base, key string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := invoke(t, "local", "add", "exa", "--base-url", base, "--key-file", path, "--json")
	if code != 0 || strings.Contains(out+stderr, key) {
		t.Fatalf("add %d: %s %s", code, out, stderr)
	}
}

func servicePID(t *testing.T) int {
	t.Helper()
	dir, _ := client.StateDir()
	b, err := os.ReadFile(filepath.Join(dir, "local", "server.json"))
	if err != nil {
		t.Fatal(err)
	}
	var st struct{ PID int }
	if err = json.Unmarshal(b, &st); err != nil || st.PID < 2 || st.PID == os.Getpid() {
		t.Fatalf("state %s %v", b, err)
	}
	return st.PID
}

func kill(t *testing.T) {
	t.Helper()
	service, err := local.Open()
	if err != nil {
		t.Fatal(err)
	}
	before, err := service.Status()
	if err != nil {
		t.Fatal(err)
	}
	p, err := os.FindProcess(servicePID(t))
	if err == nil {
		err = p.Kill()
	}
	if err != nil {
		t.Fatal(err)
	}
	// A busy computer takes a moment to end it. A request sent meanwhile would be
	// lost half way, which is not what is tested here.
	for range 200 {
		c, err := net.DialTimeout("tcp", strings.TrimPrefix(before.Address, "http://"), time.Second)
		if err != nil {
			return
		}
		c.Close()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the service is still there")
}

func searchOK(t *testing.T, query string) {
	t.Helper()
	code, out, stderr := invoke(t, "search", query, "--json")
	if code != 0 || oneObject(t, out)["status"] != "succeeded" || strings.Contains(out+stderr, upstreamKey) {
		t.Fatalf("search %q: %d %s %s", query, code, out, stderr)
	}
}

func TestLocalFromNothingToResult(t *testing.T) {
	base, _ := localProfile(t)
	code, _, stderr := invoke(t, "search", "q")
	if code != 3 || !strings.Contains(stderr, "soseek setup") {
		t.Fatalf("a new user is not told what to do: %d %s", code, stderr)
	}
	if code, _, stderr = invoke(t, "local", "add", "exa"); code != 2 || !strings.Contains(stderr, "EXA_API_KEY") {
		t.Fatalf("missing key: %d %s", code, stderr)
	}
	addExa(t, base, upstreamKey)
	searchOK(t, "first")
	first := servicePID(t)
	searchOK(t, "second")
	if servicePID(t) != first {
		t.Fatal("each command started its own service")
	}
	// A crash must not need any repair by the user.
	kill(t)
	searchOK(t, "after a crash")
	// The same while commands keep arriving: each one must still get its result.
	for i := range 8 {
		kill(t)
		searchOK(t, fmt.Sprintf("crash %d", i))
	}
	if code, _, stderr = invoke(t, "research", "q", "--json"); code == 0 || !strings.Contains(stderr, "soseek local add openai") {
		t.Fatalf("research without a model: %d %s", code, stderr)
	}
	if code, out, _ := invoke(t, "pending", "list", "--json"); code != 0 || len(oneObject(t, out)["pending"].([]any)) != 0 {
		t.Fatalf("a refused request is still pending: %s", out)
	}
	if code, out, _ := invoke(t, "local", "stop", "--json"); code != 0 || oneObject(t, out)["was_running"] != true {
		t.Fatalf("stop %d %s", code, out)
	}
	service, _ := local.Open()
	if st, err := service.Status(); err != nil || st.Running {
		t.Fatalf("still running: %+v %v", st, err)
	}
}

func TestLocalReplacedKeyTakesEffect(t *testing.T) {
	base, _ := localProfile(t)
	addExa(t, base, "wrong-key")
	code, _, stderr := invoke(t, "search", "q", "--json")
	if code != 4 || !strings.Contains(stderr, "soseek local add exa") {
		t.Fatalf("a rejected key gives no next step: %d %s", code, stderr)
	}
	addExa(t, base, upstreamKey)
	searchOK(t, "q")
}

func TestLocalParallelCommandsShareOneService(t *testing.T) {
	base, searches := localProfile(t)
	addExa(t, base, upstreamKey)
	const n = 10
	var wg sync.WaitGroup
	codes := make([]int, n)
	for i := range n {
		wg.Go(func() { codes[i], _, _ = invoke(t, "search", fmt.Sprintf("query %d", i), "--json") })
	}
	wg.Wait()
	for i, code := range codes {
		if code != 0 {
			t.Errorf("command %d exited %d", i, code)
		}
	}
	if searches.Load() != n {
		t.Fatalf("%d upstream searches for %d commands", searches.Load(), n)
	}
	// Commands that lost the race to start the service must not leave a process
	// behind that takes over once the user stops it.
	started := time.Now()
	if code, _, stderr := invoke(t, "local", "stop"); code != 0 || time.Since(started) > 5*time.Second {
		t.Fatalf("stop took %v: %d %s", time.Since(started), code, stderr)
	}
	time.Sleep(300 * time.Millisecond)
	service, _ := local.Open()
	if st, _ := service.Status(); st.Running {
		t.Fatal("the service came back after it was stopped")
	}
}

func TestLocalKeepsAnExistingLogin(t *testing.T) {
	base, searches := localProfile(t)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"schema_version":"1.0"}`) }))
	defer remote.Close()
	dir, _ := client.ConfigDir()
	token := filepath.Join(dir, "client-token")
	if err := client.WriteSecret(token, []byte("remote-token")); err != nil {
		t.Fatal(err)
	}
	if err := client.WritePrivate(filepath.Join(dir, "client.json"), client.Config{Server: remote.URL, TokenFile: token}); err != nil {
		t.Fatal(err)
	}
	where := func() any {
		t.Helper()
		code, out, stderr := invoke(t, "doctor", "--json")
		if code != 0 {
			t.Fatalf("doctor %d %s", code, stderr)
		}
		return oneObject(t, out)["server"]
	}
	addExa(t, base, upstreamKey)
	if where() != remote.URL {
		t.Fatal("adding a key silently moved commands off the server")
	}
	if code, _, stderr := invoke(t, "local", "on"); code != 0 || where() != "local" {
		t.Fatalf("on: %s", stderr)
	}
	searchOK(t, "q")
	if code, _, stderr := invoke(t, "local", "off"); code != 0 || where() != remote.URL || searches.Load() != 1 {
		t.Fatalf("off: %s", stderr)
	}
	t.Setenv("SOSEEK_URL", "local")
	if where() != "local" {
		t.Fatal("one command cannot choose this computer")
	}
}

func TestLocalKeyIsNotSentToAnotherAddress(t *testing.T) {
	base, _ := localProfile(t)
	t.Setenv("OPENAI_API_KEY", "usual-account-key")
	code, out, _ := invoke(t, "local", "add", "openai", "--model", "m", "--base-url", base, "--json")
	if code != 0 {
		t.Fatalf("add %d %s", code, out)
	}
	dir, _ := client.ConfigDir()
	if _, err := os.Stat(filepath.Join(dir, "local", "keys", "openai.key")); !os.IsNotExist(err) {
		t.Fatal("the usual key was configured for a different service")
	}
	if code, _, _ = invoke(t, "local", "add", "openai", "--model", "m", "--base-url", "https://models.example.org/v1"); code != 2 {
		t.Fatal("a remote model without a key was accepted silently")
	}
}

func TestLocalNewKeyKeepsItsAddress(t *testing.T) {
	base, _ := localProfile(t)
	addExa(t, base, "expired")
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte(upstreamKey), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := invoke(t, "local", "add", "exa", "--key-file", path); code != 0 {
		t.Fatal(stderr)
	}
	searchOK(t, "q") // only the custom address accepts this key
	t.Setenv("EXA_API_KEY", "usual-account-key")
	if code, _, stderr := invoke(t, "local", "add", "exa"); code != 2 || !strings.Contains(stderr, "needs a key") {
		t.Fatalf("the usual key would go to a custom address: %d %s", code, stderr)
	}
}

func TestLocalSetupIsSavedDespiteVariable(t *testing.T) {
	base, _ := localProfile(t)
	t.Setenv("SOSEEK_URL", "local")
	addExa(t, base, upstreamKey)
	t.Setenv("SOSEEK_URL", "")
	searchOK(t, "q")
}

func TestLocalSettingsChangeWaitsForRunningTask(t *testing.T) {
	base, searches := localProfile(t)
	release := make(chan struct{})
	var once sync.Once
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		fmt.Fprint(w, `{"results":[{"url":"https://go.dev/","title":"Go","highlights":["text"]}],"costDollars":{"total":0.007}}`)
	}))
	defer slow.Close()
	defer once.Do(func() { close(release) })
	addExa(t, slow.URL, upstreamKey)
	code, out, stderr := invoke(t, "search", "slow", "--detach", "--json")
	if code != 0 {
		t.Fatalf("detach %d %s", code, stderr)
	}
	id := oneObject(t, out)["run_id"].(string)
	first := servicePID(t)
	time.Sleep(400 * time.Millisecond) // let the worker claim it
	addExa(t, base, upstreamKey)
	if code, _, stderr = invoke(t, "runs", "get", id, "--json"); code != 0 || !strings.Contains(stderr, "still working") || servicePID(t) != first {
		t.Fatalf("a running task was interrupted: %d %s", code, stderr)
	}
	once.Do(func() { close(release) })
	if code, out, _ = invoke(t, "runs", "wait", id, "--json"); code != 0 || oneObject(t, out)["status"] != "succeeded" {
		t.Fatalf("the task was lost: %d %s", code, out)
	}
	searchOK(t, "with the new settings")
	if searches.Load() != 1 {
		t.Fatal("new settings were never applied")
	}
}

func TestOpenSignsTheBrowserInWithoutTheToken(t *testing.T) {
	base, _ := localProfile(t)
	addExa(t, base, upstreamKey)
	opened := ""
	saved := openBrowser
	openBrowser = func(address string) error { opened = address; return nil }
	defer func() { openBrowser = saved }()
	code, out, stderr := invoke(t, "open")
	page, ticket, ok := strings.Cut(opened, "#ticket=")
	if code != 0 || !ok || !strings.HasPrefix(page, "http://127.0.0.1:") || strings.Contains(out, ticket) {
		t.Fatalf("%d opened %q, said %q %s", code, opened, out, stderr)
	}
	dir, _ := client.StateDir()
	token, _ := os.ReadFile(filepath.Join(dir, "local", "token"))
	if strings.Contains(opened, strings.TrimSpace(string(token))) {
		t.Fatal("the link contains the access token")
	}
	origin := strings.TrimSuffix(page, "/admin/")
	r, _ := http.NewRequest("POST", page+"api/session", strings.NewReader(`{"ticket":"`+ticket+`"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", origin)
	r.Header.Set("X-Soseek-Admin", "1")
	if res, err := http.DefaultClient.Do(r); err != nil || res.StatusCode != 200 {
		t.Fatalf("the link does not sign in: %v %v", res, err)
	}
}
