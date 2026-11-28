// Command wink is the command-line interface for the Wink Platform.
package main

import (
	"os"

	"golang.org/x/term"

	"github.com/wink-travel/cli/internal/cmd"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

func main() {
	streams := output.IO{
		Out:    os.Stdout,
		Err:    os.Stderr,
		TTY:    term.IsTerminal(int(os.Stdout.Fd())),
		ErrTTY: term.IsTerminal(int(os.Stderr.Fd())),
		Getenv: os.Getenv,
	}
	os.Exit(cmd.Execute(version.Get(), os.Args[1:], streams))
}
