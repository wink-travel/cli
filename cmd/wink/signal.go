package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/procgroup"
)

// interruptible returns a context that the first interrupt cancels. A second one calls atOnce,
// which ends the process.
func interruptible(parent context.Context, atOnce func()) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	interrupts := make(chan os.Signal, 2)
	signal.Notify(interrupts, os.Interrupt)
	done := make(chan struct{})
	go func() {
		for first := true; ; first = false {
			select {
			case <-done:
				return
			case <-interrupts:
			}
			if !first {
				atOnce()
				return
			}
			cancel()
		}
	}()
	return ctx, func() {
		signal.Stop(interrupts)
		close(done)
		cancel()
	}
}

// die stops the helpers wink started and ends the process as an interrupt would have.
func die() {
	procgroup.KillHelpers()
	signal.Reset(os.Interrupt)
	if self, err := os.FindProcess(os.Getpid()); err == nil && self.Signal(os.Interrupt) == nil {
		return
	}
	// Where a process cannot interrupt itself.
	os.Exit(clierr.General)
}
