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
	dieBy(procgroup.KillHelpers, func() { signal.Reset(os.Interrupt) }, interruptSelf, os.Exit)
}

// dieBy is die with every effect on the process given, so that a test outlives it.
func dieBy(killHelpers, resetInterrupts func(), interrupt func() error, exit func(code int)) {
	killHelpers()
	resetInterrupts()
	if interrupt() == nil {
		return
	}
	// Where a process cannot interrupt itself.
	exit(clierr.General)
}

// interruptSelf sends this process an interrupt.
func interruptSelf() error {
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	return self.Signal(os.Interrupt)
}
