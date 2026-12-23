//go:build !(darwin || linux || freebsd || netbsd || openbsd || dragonfly)

package local

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

const supported = false

var errUnsupported = errors.New("local mode is not supported on this system")

func locked(string) bool { return false }
func acquire(context.Context, string, time.Duration) (*os.File, error) {
	return nil, errUnsupported
}
func detach(*exec.Cmd)                               {}
func requestDrain(int) error                         { return errUnsupported }
func terminate(int) error                            { return errUnsupported }
func drainRequested(context.Context) <-chan struct{} { return nil }
