// Command devserver runs the real service with invented data and an invented
// upstream, for work on the web console and for timing. It needs no key, makes
// no request to the internet, and keeps everything in a temporary folder.
//
//	go run ./internal/devserver
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/server"
	"github.com/jstar0/soseek/internal/store"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18777", "address of the console")
	tasks := flag.Int("tasks", 90, "how many past tasks to invent")
	delay := flag.Float64("delay", 1, "upstream speed: 1 is realistic, 0 answers at once")
	dir := flag.String("dir", "", "folder for the data; a temporary one by default")
	flag.Parse()
	if err := run(*listen, *tasks, *delay, *dir); err != nil {
		fmt.Fprintln(os.Stderr, "devserver:", err)
		os.Exit(1)
	}
}

func run(listen string, tasks int, delay float64, dir string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if dir == "" {
		temporary, err := os.MkdirTemp("", "soseek-dev-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(temporary)
		dir = temporary
	}
	up := &upstream{delay: delay}
	fake := httptest.NewServer(up)
	defer fake.Close()
	cfg, err := settings(dir, listen, fake.URL)
	if err != nil {
		return err
	}
	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	tokens := []string{}
	for _, person := range []struct {
		name  string
		daily int64
		only  []string
	}{{"Alex", 5_000_000, nil}, {"Research agent", 3_000_000, nil}, {"CI", 500_000, []string{"exa", "firecrawl"}}} {
		p, token, err := db.CreatePrincipal(ctx, person.name, person.daily*100, person.only)
		if err != nil {
			return err
		}
		if len(tokens) == 0 {
			if err = db.GrantAdmin(ctx, p.ID); err != nil {
				return err
			}
		}
		tokens = append(tokens, token)
	}
	ready := make(chan string, 1)
	go func() {
		base := <-ready
		up.scale(0.02)
		began := time.Now()
		if err := invent(ctx, base, tokens, tasks); err != nil {
			log.Print("inventing tasks: ", err)
		}
		if err := spread(cfg.Database, began, tasks); err != nil {
			log.Print("spreading tasks: ", err)
		}
		up.scale(delay)
		_ = os.WriteFile(filepath.Join(dir, "token"), []byte(tokens[0]), 0600)
		fmt.Printf("\nConsole  %s/admin/\nToken    %s\nFolder   %s\n\n", base, tokens[0], dir)
	}()
	public := func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.IPv4(93, 184, 216, 34)}}, nil
	}
	return server.Run(ctx, cfg, db, server.Options{Resolve: public, Ready: func(a net.Addr) error { ready <- "http://" + a.String(); return nil }})
}

func settings(dir, listen, upstream string) (core.Config, error) {
	key := filepath.Join(dir, "example.key")
	if err := os.WriteFile(key, []byte("invented-key\n"), 0600); err != nil {
		return core.Config{}, err
	}
	channel := func(id, provider, model string, bound int64, operations ...string) core.Channel {
		bounds := map[string]int64{}
		for _, op := range operations {
			bounds[op] = bound
		}
		return core.Channel{ID: id, Provider: provider, BaseURL: upstream + "/" + id, KeyFile: key, QuotaGroup: id, Model: model, RPM: 6000, Concurrency: 8, TimeoutSeconds: 30, Operations: operations, CostBounds: bounds}
	}
	firecrawl := channel("firecrawl", "firecrawl", "", 10_000, "search", "read")
	firecrawl.Prices = &core.Prices{Credit: 0.002}
	own := filepath.Join(dir, "missing.key")
	backup := channel("backup", "openai", "gpt-example", 100_000, "planner")
	backup.KeyFile = own
	model := channel("model", "openai", "example-large", 40_000, "planner")
	model.Prices = &core.Prices{InputPerMillion: 1.25, OutputPerMillion: 10}
	cfg := core.Config{Listen: listen, Database: filepath.Join(dir, "state", "soseek.db"), ArtifactDir: filepath.Join(dir, "state", "artifacts"),
		SearchOrder: []string{"exa", "tavily", "firecrawl"}, ReadOrder: []string{"exa", "firecrawl"}, PlannerChannel: "model", PlannerFallbacks: []string{"backup"},
		Limits:   core.Limits{Workers: 8, Queue: 5000, IdentityActive: 8, DailyMicros: 5_000_000, DefaultRunMicros: 250_000, CacheSeconds: 1},
		Channels: []core.Channel{channel("exa", "exa", "", 50_000, "search", "read", "find_similar"), channel("tavily", "tavily", "", 16_000, "search", "read"), firecrawl, model, backup}}
	// Spending is real for the engine, so invented tasks get room and the
	// limits people see are set once they are done.
	config.Defaults(&cfg)
	cfg.Revision = "dev"
	return cfg, config.Validate(cfg)
}

var topics = []struct{ question, title, host, fact string }{
	{"Which Go 1.27 package implements post-quantum signatures?", "Go 1.27 Release Notes", "go.dev", "The new crypto/mldsa package implements ML-DSA as specified in FIPS 204."},
	{"SQLite WAL mode default auto-checkpoint threshold", "Write-Ahead Logging", "www.sqlite.org", "By default, a checkpoint runs when the WAL file reaches 1000 pages."},
	{"PostgreSQL autovacuum_vacuum_max_threshold default", "Automatic Vacuuming", "www.postgresql.org", "The default is 100,000,000 tuples. Setting it to -1 disables the limit."},
	{"Compare rate limits of the main web search APIs for a small team", "Rate limits", "docs.example.com", "The free plan allows ten requests per minute; paid plans start at sixty."},
	{"Kubernetes 1.38 release date and removed APIs", "Kubernetes 1.38", "kubernetes.io", "Kubernetes 1.38.0 was released on 16 December 2026."},
	{"How does DNS rebinding bypass a loopback check?", "DNS rebinding", "example.org", "A name can resolve to a public address first and to a loopback address later."},
	{"Rust 1.100 stabilized features", "Announcing Rust 1.100.0", "blog.rust-lang.org", "This release stabilizes several const functions and improves diagnostics."},
	{"小型团队自建搜索服务要注意哪些安全问题？", "自建服务安全清单", "example.cn", "管理接口只监听回环地址，访问令牌按人发放并设置每日限额。"},
	{"Python 3.15 lazy imports: how to opt out per module", "What's new in Python 3.15", "docs.python.org", "PEP 810 adds explicit lazy imports; a filter can disable them per module."},
	{"Latest Node.js LTS codename and V8 version", "Node.js releases", "nodejs.org", "Node.js 26 is the current LTS line, codenamed Lithium."},
	{"比较 SQLite 和 PostgreSQL 作为任务队列的并发写入能力", "并发写入对比", "example.cn", "SQLite 同一时间只允许一个写入者；PostgreSQL 按行加锁。"},
	{"HTTP/3 deployment pitfalls with UDP rate limiting", "Deploying HTTP/3", "www.rfc-editor.org", "Many networks rate-limit UDP, so clients must fall back to HTTP/2."},
}

// upstream imitates search, reading and model services well enough for the real
// adapters. Every text it returns is invented or a short factual sentence.
type upstream struct {
	mu    sync.Mutex
	delay float64
}

func (u *upstream) scale(d float64) { u.mu.Lock(); u.delay = d; u.mu.Unlock() }
func (u *upstream) wait(from, to int) {
	u.mu.Lock()
	d := u.delay
	u.mu.Unlock()
	time.Sleep(time.Duration(d * float64(from+rand.IntN(max(1, to-from))) * float64(time.Millisecond)))
}

func pick(text string) int {
	best, score := 0, -1
	for i, topic := range topics {
		if strings.Contains(text, topic.question) || strings.Contains(text, topic.host+"/") {
			return i
		}
	}
	for i, topic := range topics {
		n := 0
		for _, word := range strings.Fields(strings.ToLower(topic.question)) {
			if strings.Contains(strings.ToLower(text), word) {
				n++
			}
		}
		if n > score {
			best, score = i, n
		}
	}
	return best
}

func (u *upstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	var plain strings.Builder
	encoder := json.NewEncoder(&plain)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(body)
	encoded := []byte(plain.String())
	h := fnv.New32a()
	h.Write(encoded)
	chance := h.Sum32() % 100
	reply := func(v any) { w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(v) }
	topic := topics[pick(string(encoded))]
	page := "https://" + topic.host + "/reference"
	results := func(text string) []any {
		out := []any{map[string]any{"url": page, "title": topic.title, "highlights": []string{topic.fact}, "content": topic.fact, "description": topic.fact, "text": text, "publishedDate": "2026-12-02T00:00:00Z"}}
		for i, name := range []string{"Discussion", "A practical guide", "Changelog", "Notes from production"} {
			other := topics[(pick(string(encoded))+i+1)%len(topics)]
			out = append(out, map[string]any{"url": fmt.Sprintf("https://%s/%s", other.host, strings.ReplaceAll(strings.ToLower(name), " ", "-")), "title": name + ": " + topic.title, "highlights": []string{topic.fact + " " + other.fact}, "content": topic.fact, "description": topic.fact, "text": text})
		}
		return out
	}
	switch path := r.URL.Path; {
	case strings.HasSuffix(path, "/chat/completions"):
		u.wait(1200, 4200)
		if chance < 5 {
			w.WriteHeader(503)
			return
		}
		usage := map[string]any{"prompt_tokens": 3000 + chance*90, "completion_tokens": 180 + chance*4}
		messages, _ := body["messages"].([]any)
		turns := 0
		for _, m := range messages {
			if role, _ := m.(map[string]any)["role"].(string); role == "assistant" {
				turns++
			}
		}
		name, args := "finish", map[string]any{"summary": "", "gaps": []string{}, "answer": topic.fact + " [S1]\n\nThe other sources repeat this without adding evidence [S2]."}
		if turns == 0 && chance < 60 {
			name, args = "read", map[string]any{"url": page, "about": topic.question}
		} else if chance > 88 {
			args["gaps"] = []string{"No second independent source was found."}
		}
		encodedArgs, _ := json.Marshal(args)
		reply(map[string]any{"model": body["model"], "usage": usage, "choices": []any{map[string]any{"finish_reason": "tool_calls", "message": map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{map[string]any{"id": fmt.Sprint("c", h.Sum32()), "type": "function", "function": map[string]any{"name": name, "arguments": string(encodedArgs)}}}}}}})
	case strings.HasSuffix(path, "/scrape"):
		u.wait(700, 2600)
		reply(map[string]any{"success": true, "data": map[string]any{"markdown": article(topic.title, topic.fact), "metadata": map[string]any{"title": topic.title, "sourceURL": page, "creditsUsed": 1}}})
	case strings.HasPrefix(path, "/firecrawl"):
		u.wait(500, 1500)
		reply(map[string]any{"success": true, "creditsUsed": 2, "data": map[string]any{"web": results("")}})
	case strings.HasPrefix(path, "/tavily"):
		u.wait(300, 1100)
		if chance < 9 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			return
		}
		reply(map[string]any{"results": results(""), "usage": map[string]any{"credits": 1}})
	case strings.HasSuffix(path, "/contents"):
		u.wait(400, 1800)
		if chance < 6 {
			w.WriteHeader(500)
			return
		}
		reply(map[string]any{"results": results(article(topic.title, topic.fact))[:1], "costDollars": map[string]any{"total": 0.001}})
	default:
		u.wait(250, 900)
		if chance < 3 {
			w.WriteHeader(500)
			return
		}
		reply(map[string]any{"results": results(""), "costDollars": map[string]any{"total": 0.007}})
	}
}

func article(title, fact string) string {
	filler := strings.Repeat("This section explains background that the question does not ask about. ", 12)
	return "# " + title + "\n\n" + filler + "\n\n## Details\n\n" + fact + "\n\n## History\n\n" + filler + "\n\n## Compatibility\n\n" + filler
}

// invent runs real tasks against the invented upstream.
func invent(ctx context.Context, base string, tokens []string, n int) error {
	random := rand.New(rand.NewPCG(1, 2))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i := range n {
		topic := topics[random.IntN(len(topics))]
		req := core.Request{Operation: "search", Query: topic.question, Fresh: true}
		switch k := random.IntN(10); {
		case k < 3:
			req.Operation = "answer"
		case k < 5:
			req.Operation, req.Query, req.URL = "read", "", "https://"+topic.host+"/reference"
		case k == 5:
			req.Providers = []string{"exa", "tavily"}
		case k == 6:
			req.Provider = "firecrawl"
		}
		token := tokens[[]int{0, 0, 0, 1, 1, 1, 1, 2}[random.IntN(8)]]
		if token == tokens[2] { // this one may not use a model
			req = core.Request{Operation: "search", Query: topic.question, Provider: "exa", Fresh: true}
		}
		c, err := client.New(base, token)
		if err != nil {
			return err
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			run, err := c.Submit(ctx, req, fmt.Sprintf("invented-%06d", i))
			for err == nil && !core.Terminal(run.Status) && ctx.Err() == nil {
				time.Sleep(20 * time.Millisecond)
				run, err = c.Run(ctx, run.ID)
			}
			if err != nil {
				log.Printf("task %d: %v", i, err)
			}
		})
	}
	wg.Wait()
	return nil
}

// spread moves the invented tasks into the past days, stretches their upstream
// calls to realistic lengths, and adds a month of spending.
func spread(database string, began time.Time, n int) error {
	db, err := sql.Open("sqlite", database)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err = db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		return err
	}
	random := rand.New(rand.NewPCG(3, 4))
	rows, err := db.Query(`SELECT id FROM runs ORDER BY created_at DESC`)
	if err != nil {
		return err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	now := time.Now()
	at := now
	for i, id := range ids {
		at = at.Add(-time.Duration(float64(3*time.Minute) * (0.1 + random.ExpFloat64()) * (1 + float64(i)/8)))
		var result sql.NullString
		if err = db.QueryRow(`SELECT result FROM runs WHERE id=?`, id).Scan(&result); err != nil {
			return err
		}
		var r core.Result
		_ = json.Unmarshal([]byte(result.String), &r)
		var first time.Time
		end := at.Add(40 * time.Millisecond)
		for j := range r.Attempts {
			a := &r.Attempts[j]
			if first.IsZero() {
				first = a.StartedAt
			}
			length := 40 * time.Millisecond
			if a.FinishedAt != nil {
				length = a.FinishedAt.Sub(a.StartedAt) * 45
			}
			a.StartedAt = at.Add(30*time.Millisecond + a.StartedAt.Sub(first)*45)
			finished := a.StartedAt.Add(length)
			a.FinishedAt = &finished
			if finished.After(end) {
				end = finished
			}
			data, _ := json.Marshal(a)
			if _, err = db.Exec(`UPDATE attempts SET data=? WHERE id=?`, string(data), a.ID); err != nil {
				return err
			}
		}
		data, _ := json.Marshal(r)
		if _, err = db.Exec(`UPDATE runs SET created_at=?,updated_at=?,result=? WHERE id=?`, at.UnixNano(), end.UnixNano(), string(data), id); err != nil {
			return err
		}
		if _, err = db.Exec(`UPDATE ledger SET accepted_day=? WHERE run_id=?`, at.UTC().Format("2006-01-02"), id); err != nil {
			return err
		}
	}
	people := []string{}
	if rows, err = db.Query(`SELECT id FROM principals ORDER BY rowid`); err != nil {
		return err
	}
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		people = append(people, id)
	}
	rows.Close()
	if n > 0 {
		for day := 1; day < 30; day++ {
			date := now.AddDate(0, 0, -day)
			busy := 0.35 + random.Float64()
			if d := date.Weekday(); d == time.Saturday || d == time.Sunday {
				busy *= 0.35
			}
			for i, id := range people {
				share := []float64{0.45, 1, 0.12}[i%3] * busy
				for k := range int(6 * share * 2) {
					if err = past(db, random, fmt.Sprintf("run_past-%d-%d-%d", day, i, k), id, date.Add(-time.Duration(random.IntN(600))*time.Minute)); err != nil {
						return err
					}
				}
			}
		}
	}
	for i, daily := range []int64{5_000_000, 3_000_000, 500_000} {
		if i < len(people) {
			_, _ = db.Exec(`UPDATE principals SET daily_micros=? WHERE id=?`, daily, people[i])
		}
	}
	_ = began
	return nil
}

// past adds a task whose content has expired and only its accounting is left.
func past(db *sql.DB, random *rand.Rand, id, person string, at time.Time) error {
	if _, err := db.Exec(`INSERT INTO runs(id,principal_id,status,request,plan,principal,revision,budget,created_at,updated_at,deadline,expired) VALUES(?,?,'succeeded','{}','{}','{}','dev',0,?,?,?,1)`, id, person, at.UnixNano(), at.Add(3*time.Second).UnixNano(), at.UnixNano()); err != nil {
		return err
	}
	var reported, estimated int64
	for n := range 1 + random.IntN(3) {
		a := core.Attempt{ID: fmt.Sprintf("%s-%d", id, n), RunID: id, Provider: "exa", Channel: "exa", Operation: "search", Status: "succeeded", StartedAt: at.Add(time.Duration(n) * time.Second)}
		a.Usage = core.Usage{CostKnown: true, ReportedMicros: 7000}
		if n > 0 {
			a.Provider, a.Channel, a.Operation = "openai", "model", "planner"
			a.Usage = core.Usage{EstimatedMicros: 5000 + random.Int64N(16000)}
		} else if random.IntN(6) == 0 {
			a.Provider, a.Channel, a.Usage = "firecrawl", "firecrawl", core.Usage{EstimatedMicros: 4000}
		}
		finished := a.StartedAt.Add(900 * time.Millisecond)
		a.FinishedAt = &finished
		reported, estimated = reported+a.Usage.ReportedMicros, estimated+a.Usage.EstimatedMicros
		data, _ := json.Marshal(a)
		if _, err := db.Exec(`INSERT INTO attempts(id,run_id,status,reported,estimated,data) VALUES(?,?,?,?,?,?)`, a.ID, id, a.Status, a.Usage.ReportedMicros, a.Usage.EstimatedMicros, string(data)); err != nil {
			return err
		}
	}
	_, err := db.Exec(`INSERT INTO ledger(run_id,principal_id,accepted_day,reported,estimated,updated_at) VALUES(?,?,?,?,?,?)`, id, person, at.UTC().Format("2006-01-02"), reported, estimated, at.UnixNano())
	return err
}
