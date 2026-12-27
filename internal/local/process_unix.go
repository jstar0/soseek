//go:build darwin || linux || freebsd || netbsd || openbsd || dragonfly

package local

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const supported = true

// locked tests the lock without waiting. The kernel releases it when its holder
// exits for any reason.
func locked(path string) bool {
	f, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

// acquire returns nil without an error when another service holds the lock. It
// must not wait for that one: a process left waiting would take over as soon as
// the user stops the service.
func acquire(ctx context.Context, path string, wait time.Duration) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	// A status check shares the lock for an instant, which also makes this fail.
	for deadline := time.Now().Add(wait); ; {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, err
		}
		if locked(path) || time.Now().After(deadline) || ctx.Err() != nil {
			f.Close()
			return nil, ctx.Err()
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// detach keeps the service alive after the terminal closes.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func requestDrain(pid int) error { return syscall.Kill(pid, syscall.SIGHUP) }
func terminate(pid int) error    { return syscall.Kill(pid, syscall.SIGTERM) }

// controls turns signals into a context that ends on stop and a channel that
// receives each request to drain.
func controls(parent context.Context) (context.Context, <-chan struct{}, func()) {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP)
	drain := make(chan struct{}, 1)
	go func() {
		defer signal.Stop(signals)
		for {
			select {
			case <-signals:
				select {
				case drain <- struct{}{}:
				default:
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return ctx, drain, stop
}
