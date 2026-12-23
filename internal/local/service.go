package local

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/config"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/server"
	"github.com/jstar0/soseek/internal/store"
)

// ServerURL is a stable name for the local service. The real loopback port can
// change between starts, and saved pending requests must survive that.
const ServerURL = "http://localhost"

const startTimeout = 15 * time.Second

type state struct {
	PID         int    `json:"pid"`
	Address     string `json:"address"`
	Fingerprint string `json:"fingerprint"`
}

// running trusts the state file only while the service holds its lock, so a
// crashed service or a reused process ID is never mistaken for a live one.
func (s *Service) running() (state, bool) {
	var st state
	if !locked(s.lockPath()) {
		return st, false
	}
	b, err := client.ReadPrivate(s.statePath())
	if err != nil || json.Unmarshal(b, &st) != nil || st.Address == "" || st.PID <= 1 {
		return st, false
	}
	return st, true
}

// fingerprint covers everything a running service has already read: settings,
// keys, this program, and the proxy variables it inherited.
func (s *Service) fingerprint() (string, error) {
	h := sha256.New()
	b, err := os.ReadFile(s.ConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotConfigured
	}
	if err != nil {
		return "", err
	}
	h.Write(b)
	var c core.Config
	_ = json.Unmarshal(b, &c)
	files := []string{s.Command[0]}
	for _, ch := range c.Channels {
		if ch.KeyFile != "" {
			path := ch.KeyFile
			if !filepath.IsAbs(path) {
				path = filepath.Join(s.configDir, path)
			}
			files = append(files, path)
		}
	}
	for _, path := range files {
		if info, err := os.Stat(path); err == nil {
			fmt.Fprintf(h, "\n%s %d %d", path, info.Size(), info.ModTime().UnixNano())
		}
	}
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy"} {
		fmt.Fprintf(h, "\n%s=%s", name, os.Getenv(name))
	}
	fmt.Fprintf(h, "\n%s", core.Version)
	return hex.EncodeToString(h.Sum(nil)[:12]), nil
}

// Ensure returns the address of a service that uses the current settings,
// starting or replacing one when needed. A service that is busy is never
// interrupted; it is used as it is and stale reports that.
func (s *Service) Ensure(ctx context.Context) (address string, stale bool, err error) {
	want, err := s.fingerprint()
	if err != nil {
		return "", false, err
	}
	if err = os.MkdirAll(s.stateDir, 0700); err != nil {
		return "", false, err
	}
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	var exited chan error
	var draining time.Time
	for {
		if st, ok := s.running(); ok {
			if st.Fingerprint == want {
				return st.Address, false, nil
			}
			if draining.IsZero() {
				draining = time.Now()
				_ = requestDrain(st.PID)
			} else if time.Since(draining) > 2*time.Second {
				return st.Address, true, nil
			}
		} else if exited == nil && !locked(s.lockPath()) {
			if exited, err = s.spawn(); err != nil {
				return "", false, err
			}
		}
		select {
		case err := <-exited:
			if err != nil {
				return "", false, fmt.Errorf("the local service could not start: %s (log: %s)", s.lastLog(), s.LogPath())
			}
			exited = nil // another command started it first
		case <-ctx.Done():
			return "", false, fmt.Errorf("the local service did not become ready: %s (log: %s)", s.lastLog(), s.LogPath())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (s *Service) spawn() (chan error, error) {
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(s.LogPath()); err == nil && info.Size() > 1<<20 {
		flags |= os.O_TRUNC
	}
	log, err := os.OpenFile(s.LogPath(), flags, 0600)
	if err != nil {
		return nil, err
	}
	defer log.Close()
	cmd := exec.Command(s.Command[0], s.Command[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = s.stateDir, log, log
	detach(cmd)
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	return exited, nil
}

func (s *Service) lastLog() string {
	f, err := os.Open(s.LogPath())
	if err != nil {
		return "no log was written"
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > 4096 {
		_, _ = f.Seek(-4096, io.SeekEnd)
	}
	b, _ := io.ReadAll(f)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	return strings.TrimPrefix(lines[len(lines)-1], "soseek: ")
}

// Serve is the background process. It exits quietly when another one is active.
func (s *Service) Serve(ctx context.Context) error {
	fingerprint, err := s.fingerprint()
	if err != nil {
		return err
	}
	cfg, err := config.Load(s.ConfigPath())
	if err != nil {
		return err
	}
	if host, _, err := net.SplitHostPort(cfg.Listen); err != nil || !Loopback("http://"+net.JoinHostPort(host, "0")) {
		return errors.New("the local service listens only on this computer; run soseekd to share one with others")
	}
	lock, err := acquire(ctx, s.lockPath(), 2*time.Second)
	if err != nil {
		return err
	}
	if lock == nil {
		return nil
	}
	defer lock.Close()
	if err = os.Remove(s.statePath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = s.ensureToken(ctx, db); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	defer os.Remove(s.statePath())
	return server.Run(ctx, cfg, db, server.Options{Idle: s.Idle, Drain: drainRequested(ctx), Ready: func(addr net.Addr) error {
		return client.WritePrivate(s.statePath(), state{PID: os.Getpid(), Address: addr.String(), Fingerprint: fingerprint})
	}})
}

// ensureToken gives this computer's user an identity on their own service. The
// daily limit lives in one place, the service settings, so the identity itself
// carries none that matters.
func (s *Service) ensureToken(ctx context.Context, db *store.Store) error {
	if b, err := client.ReadPrivate(s.tokenPath()); err == nil {
		if _, err = db.Authenticate(ctx, strings.TrimSpace(string(b))); err == nil {
			return nil
		}
	}
	p, token, err := db.CreatePrincipal(ctx, "local", 1_000_000_000_000, nil)
	if err != nil {
		return err
	}
	if err = db.GrantAdmin(ctx, p.ID); err != nil {
		return err
	}
	return client.WriteSecret(s.tokenPath(), []byte(token+"\n"))
}

// Client connects to the local service, starting it first when needed. Every new
// connection looks the address up again: the service may have stopped between two
// requests, and its old port may belong to another program by now.
func (s *Service) Client(ctx context.Context) (c *client.Client, stale bool, err error) {
	if _, stale, err = s.Ensure(ctx); err != nil {
		return nil, false, err
	}
	token, err := client.ReadPrivate(s.tokenPath())
	if err != nil {
		return nil, false, err
	}
	if c, err = client.NewWithConnection(ServerURL, string(token), "direct"); err != nil {
		return nil, false, err
	}
	transport := c.HTTP.Transport.(*http.Transport)
	c.HTTP.Transport = resilient{transport}
	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		var dialer net.Dialer
		for attempt := 0; ; attempt++ {
			st, ok := s.running()
			if !ok {
				address, _, err := s.Ensure(ctx)
				if err != nil {
					return nil, err
				}
				st.Address = address
			}
			conn, err := dialer.DialContext(ctx, "tcp", st.Address)
			if err == nil || attempt == 20 || ctx.Err() != nil {
				return conn, err
			}
			time.Sleep(50 * time.Millisecond) // it is stopping or moving to a new port
		}
	}
	return c, stale, nil
}

// resilient repeats a request whose connection broke because the service went
// away. It repeats only what cannot act twice: reads, and submissions carrying
// an idempotency key, which the service stores together with the task.
type resilient struct{ next http.RoundTripper }

func (t resilient) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(r)
	for attempt := 0; err != nil && attempt < 3 && r.Context().Err() == nil; attempt++ {
		if r.Method != http.MethodGet && r.Header.Get("Idempotency-Key") == "" {
			break
		}
		again := r.Clone(r.Context())
		if r.GetBody != nil {
			body, bodyErr := r.GetBody()
			if bodyErr != nil {
				break
			}
			again.Body = body
		}
		time.Sleep(50 * time.Millisecond)
		resp, err = t.next.RoundTrip(again)
	}
	return resp, err
}

// Stop ends the service now. Queued tasks resume on the next start; a task that
// was running is recorded as interrupted and is not repeated.
func (s *Service) Stop(ctx context.Context) (bool, error) {
	st, ok := s.running()
	if !ok {
		return false, nil
	}
	if err := terminate(st.PID); err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	for locked(s.lockPath()) {
		select {
		case <-ctx.Done():
			return false, errors.New("the local service is still stopping; check soseek local status")
		case <-time.After(20 * time.Millisecond):
		}
	}
	return true, nil
}
