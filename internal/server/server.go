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
	// Console carries open sign-in links from one Run to the next.
	Console *api.Console
	// Setup lets the console change which services are used.
	Setup api.Setup
	// OffersChecked is the date shown next to the free allowances on that page.
	OffersChecked string
	// Resolve replaces name lookups in the development server.
	Resolve func(context.Context, string) ([]net.IPAddr, error)
	// Ready runs after recovery, when requests can be accepted.
	Ready func(net.Addr) error
}

// Listener can pass from one Run to the next. Closing it only stops accepting, so
// a connection made while the service reads its settings again waits for it.
type Listener struct{ *net.TCPListener }

func Listen(address string) (*Listener, error) {
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	return &Listener{ln.(*net.TCPListener)}, nil
}

func (l *Listener) Close() error   { return l.SetDeadline(time.Now()) }
func (l *Listener) Release() error { return l.TCPListener.Close() }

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
	if o.Console == nil {
		o.Console = &api.Console{}
	}
	s.WithConsole(o.Console)
	if o.Setup != nil {
		s.WithSetup(o.Setup, o.OffersChecked)
	}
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
		if _, kept := ln.(*Listener); kept {
			continue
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
	if kept, ok := ln.(*Listener); ok {
		if err = kept.SetDeadline(time.Time{}); err != nil {
			return false, err
		}
	}
	srv := &http.Server{Handler: a.track(handler), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	finished := make(chan struct{})
	watch, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		defer close(finished)
		if o.Idle > 0 || o.Drain != nil {
			quiet = a.wait(watch, db, o)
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
// always keeps it alive, because the caller may have disconnected on purpose. A
// page keeps it six times as long: the user may be away to sign up for a key, and
// a page in the background sends nothing.
func (a *activity) wait(ctx context.Context, db *store.Store, o Options) bool {
	idle, drain, draining := o.Idle, o.Drain, false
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
		quiet := a.inflight == 0 && (draining || (idle > 0 && time.Since(a.last) >= idle && time.Since(o.Console.LastUsed()) >= 6*idle))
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
