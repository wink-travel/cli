// Command wink is the command-line interface for the Wink Platform.
package main

import (
	"context"
	"io"
	"log"
	"os"

	"golang.org/x/term"

	"github.com/wink-travel/cli/internal/cmd"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// silenceStandardLog stops the standard library from printing on its own: net/http logs bytes a
// server sends out of turn, which could hold a token. wink reports through its own streams.
func silenceStandardLog() { log.SetOutput(io.Discard) }

func main() {
	silenceStandardLog()
	streams := output.IO{
		In:     os.Stdin,
		InTTY:  term.IsTerminal(int(os.Stdin.Fd())),
		Out:    os.Stdout,
		Err:    os.Stderr,
		TTY:    term.IsTerminal(int(os.Stdout.Fd())),
		ErrTTY: term.IsTerminal(int(os.Stderr.Fd())),
		Getenv: os.Getenv,
	}
	ctx, stop := interruptible(context.Background(), die)
	code := cmd.ExecuteContext(ctx, version.Get(), os.Args[1:], streams)
	stop()
	os.Exit(code)
}
