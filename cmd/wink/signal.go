package main

import (
	"context"
	"os"
	"os/signal"
)

// interruptible returns a context that the first interrupt cancels. The interrupt then goes back to
// its usual meaning, so that a second one ends the process at once.
func interruptible(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}
