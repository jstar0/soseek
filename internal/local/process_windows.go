package local

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const supported = true

func lock(f *os.File, flags uint32) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), flags|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}

// locked tests the lock without waiting. The system releases it when its holder
// exits for any reason.
func locked(path string) bool {
	f, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(lock(f, 0), windows.ERROR_LOCK_VIOLATION)
}

// acquire returns nil without an error when another service holds the lock; see
// the Unix version.
func acquire(ctx context.Context, path string, wait time.Duration) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(wait); ; {
		err = lock(f, windows.LOCKFILE_EXCLUSIVE_LOCK)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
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

// detach keeps the service alive after the terminal closes and shows no window.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS}
}

// Windows has no signals between processes, so requests are named events. The
// name holds the process ID of a service that is known to hold the lock.
func eventName(pid int, request string) (*uint16, error) {
	return windows.UTF16PtrFromString(fmt.Sprintf(`Global\soseek-local-%d-%s`, pid, request))
}

func signalEvent(pid int, request string) error {
	name, err := eventName(pid, request)
	if err != nil {
		return err
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, name)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	return windows.SetEvent(event)
}

func requestDrain(pid int) error { return signalEvent(pid, "drain") }
func terminate(pid int) error    { return signalEvent(pid, "stop") }

func controls(parent context.Context) (context.Context, <-chan struct{}, func()) {
	ctx, stop := context.WithCancel(parent)
	drain := make(chan struct{}, 1)
	wait := func(request string, then func()) {
		name, err := eventName(os.Getpid(), request)
		if err != nil {
			return
		}
		event, err := windows.CreateEvent(nil, 0, 0, name) // resets itself
		if err != nil {
			return
		}
		go func() {
			defer windows.CloseHandle(event)
			for ctx.Err() == nil {
				switch status, _ := windows.WaitForSingleObject(event, 1000); status {
				case windows.WAIT_OBJECT_0:
					then()
				case uint32(windows.WAIT_TIMEOUT):
				default:
					return
				}
			}
		}()
	}
	wait("drain", func() {
		select {
		case drain <- struct{}{}:
		default:
		}
	})
	wait("stop", stop)
	return ctx, drain, stop
}
