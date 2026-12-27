package main

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

// openBrowser is replaced in tests.
var openBrowser = func(address string) error {
	command := exec.Command("xdg-open", address)
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", address)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	}
	return launch(command)
}

// launch reports a command that fails soon. Some systems keep it running as long as
// the browser is open; that is a success and must not hold the terminal.
func launch(command *exec.Cmd) error {
	if err := command.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- command.Wait() }()
	select {
	case err := <-ended:
		return err
	case <-time.After(3 * time.Second):
		return nil
	}
}

// open shows the console, signed in. The link carries a ticket that works once
// within a minute, never the access token.
func (a *app) open(ctx context.Context, args []string) (int, error) {
	fs := a.flagset("open")
	fs.BoolVar(&a.json, "json", a.json, "output one JSON object with the link")
	show := fs.Bool("print", false, "print the link instead of opening a browser")
	if err := parseFlags(fs, args); err != nil {
		return 2, err
	}
	if fs.NArg() != 0 {
		return 2, inputError("usage: soseek open [--print]")
	}
	c, err := a.connect(ctx)
	if err != nil {
		return 3, err
	}
	address, base, err := a.consoleLink(ctx, c)
	if err != nil {
		return errorCode(err), err
	}
	if a.json {
		return 0, a.emit(map[string]any{"url": address, "expires_in": 60})
	}
	if !*show {
		if err = openBrowser(address); err == nil {
			fmt.Fprintln(a.out, "Opened "+base+"/admin/")
			return 0, nil
		}
		fmt.Fprintln(a.err, "No browser could be opened here. Open this link within one minute:")
	}
	fmt.Fprintln(a.out, address)
	return 0, nil
}
