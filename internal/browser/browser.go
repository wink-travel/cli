// Package browser opens a web address in the person's browser.
package browser

import (
	"context"
	"net/url"
	"os/exec"

	"github.com/wink-travel/cli/internal/procgroup"
)

// Command returns the program that opens address on the platform goos, or ok false when nothing
// should be opened: BROWSER is set and empty, or the address is not a web address. A non-empty
// BROWSER names the program. No shell is involved, and the address is always one argument.
func Command(goos string, lookupEnv func(string) (string, bool), address string) (name string, args []string, ok bool) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", nil, false
	}
	if browser, set := lookupEnv("BROWSER"); set {
		if browser == "" {
			return "", nil, false
		}
		return browser, []string{address}, true
	}
	switch goos {
	case "darwin":
		return "open", []string{address}, true
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", address}, true
	default:
		return "xdg-open", []string{address}, true
	}
}

// Open opens address with start, doing nothing when Command says to open nothing.
func Open(goos string, lookupEnv func(string) (string, bool), address string, start func(name string, args ...string) error) error {
	name, args, ok := Command(goos, lookupEnv, address)
	if !ok {
		return nil
	}
	return start(name, args...)
}

// Start runs a program without waiting for it, so that a browser outlives wink. What it prints is
// dropped.
func Start(name string, args ...string) error {
	// Not tied to wink's context: the browser must not be closed when wink is done or interrupted.
	command := exec.CommandContext(context.Background(), name, args...) //nolint:gosec // the person's own BROWSER, or the system opener
	// A Ctrl-C typed at wink must not close the browser.
	procgroup.Detach(command)
	if err := command.Start(); err != nil {
		return err
	}
	// Reaps the process if it ends first; its exit status is of no use here.
	go func() { _ = command.Wait() }()
	return nil
}
