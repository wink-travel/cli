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
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, term.IsTerminal))
}

// run is all of wink but the exit: it runs the command in args on the given files and returns the exit code.
func run(args []string, in, out, errOut *os.File, isTerminal func(fd int) bool) int {
	silenceStandardLog()
	ctx, stop := interruptible(context.Background(), die)
	defer stop()
	return cmd.ExecuteContext(ctx, version.Get(), args, standardStreams(in, out, errOut, isTerminal))
}

// standardStreams is where wink reads and writes, and which of those places are terminals.
func standardStreams(in, out, errOut *os.File, isTerminal func(fd int) bool) output.IO {
	return output.IO{
		In:     in,
		InTTY:  isTerminal(int(in.Fd())),
		Out:    out,
		Err:    errOut,
		TTY:    isTerminal(int(out.Fd())),
		ErrTTY: isTerminal(int(errOut.Fd())),
		Getenv: os.Getenv,
	}
}
