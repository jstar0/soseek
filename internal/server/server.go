// Package server runs the soseek service. soseekd uses it for a deployment and
// the CLI uses the same code for its on-demand local service.
package server

import (
	"context"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/jstar0/soseek/internal/api"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/credentials"
	"github.com/jstar0/soseek/internal/engine"
	"github.com/jstar0/soseek/internal/provider"
	"github.com/jstar0/soseek/internal/store"
)

type Options struct {
	// Listener replaces the configured address when set.
	Listener net.Listener
	// Idle stops the service after this long without a request or a task.
	// Zero keeps it running.
	Idle time.Duration
	// Drain, once closed, stops the service as soon as no task is active.
	Drain <-chan struct{}
	// Resolve replaces name lookups in the development server.
	Resolve func(context.Context, string) ([]net.IPAddr, error)
	// Ready runs after recovery, when requests can be accepted.
	Ready func(net.Addr) error
}

// Run serves until ctx ends or the idle/drain condition is met. Accepted tasks
// are durable, so a stopped service resumes its queue on the next start.
func Run(ctx context.Context, cfg core.Config, db *store.Store, o Options) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if err := db.Recover(ctx); err != nil {
		return err
	}
	vault, err := credentials.New(cfg)
	if err != nil {
		return err
	}
	defer vault.Close()
	ln := o.Listener
	if ln == nil {
		if ln, err = net.Listen("tcp", cfg.Listen); err != nil {
			return err
		}
	}
	upstream := provider.NewWithKeyResolver(vault.ReadKey).WithChannels(cfg.Channels)
	s := api.New(cfg, db, engine.New(cfg, db, upstream).WithResolver(o.Resolve)).WithCredentials(vault)
	s.Start(ctx)
	activity := &activity{last: time.Now()}
	log.Printf("soseek service %s revision=%s", core.Version, cfg.Revision)
	for {
		log.Printf("listening on %s", ln.Addr())
		quiet, err := serve(ctx, ln, activity, s.Handler(), db, o)
		if err != nil || !quiet {
			stop()
			s.Wait()
			return err
		}
		// A task can be accepted between the last check and the listener closing.
		// The workers are still running, so return to service until it is done.
		if n, err := db.ActiveRuns(ctx); err != nil || n == 0 {
			stop()
			s.Wait()
			return err
		}
		if ln, err = net.Listen("tcp", ln.Addr().String()); err != nil {
			if ln, err = net.Listen("tcp", cfg.Listen); err != nil {
				stop()
				s.Wait()
				return err
			}
		}
	}
}

// serve handles requests until ctx ends, or reports quiet once the service is
// idle or drained and every open request has been answered.
func serve(ctx context.Context, ln net.Listener, a *activity, handler http.Handler, db *store.Store, o Options) (quiet bool, err error) {
	defer ln.Close()
	srv := &http.Server{Handler: a.track(handler), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	finished := make(chan struct{})
	watch, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		defer close(finished)
		if o.Idle > 0 || o.Drain != nil {
			quiet = a.wait(watch, db, o.Idle, o.Drain)
		} else {
			<-watch.Done()
		}
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	if o.Ready != nil {
		if err = o.Ready(ln.Addr()); err != nil {
			cancel()
			<-finished
			return false, err
		}
	}
	err = srv.Serve(ln)
	cancel()
	<-finished
	if err != http.ErrServerClosed {
		return false, err
	}
	return quiet, nil
}

type activity struct {
	mu       sync.Mutex
	inflight int
	last     time.Time
}

func (a *activity) track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		a.inflight++
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			a.inflight--
			a.last = time.Now()
			a.mu.Unlock()
		}()
		next.ServeHTTP(w, r)
	})
}

// wait returns when the service may stop. A task that is queued or running
// always keeps it alive, because the caller may have disconnected on purpose.
func (a *activity) wait(ctx context.Context, db *store.Store, idle time.Duration, drain <-chan struct{}) bool {
	draining := false
	interval := 5 * time.Second
	if idle > 0 && idle < interval {
		interval = idle
	}
	for {
		select {
		case <-ctx.Done():
			return false
		case <-drain:
			draining, drain, interval = true, nil, 50*time.Millisecond
		case <-time.After(interval):
		}
		a.mu.Lock()
		quiet := a.inflight == 0 && (draining || (idle > 0 && time.Since(a.last) >= idle))
		a.mu.Unlock()
		if !quiet {
			continue
		}
		if n, err := db.ActiveRuns(ctx); err == nil && n == 0 {
			return true
		} else if n > 0 {
			a.mu.Lock()
			a.last = time.Now()
			a.mu.Unlock()
		}
	}
}
