package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestTheFirstInterruptCancels(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot interrupt itself on Windows")
	}
	second := make(chan struct{})
	ctx, stop := interruptible(context.Background(), func() { close(second) })
	defer stop()
	if err := interruptSelf(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("not cancelled")
	}
	select {
	case <-second:
		t.Fatal("one interrupt counted twice")
	case <-time.After(100 * time.Millisecond):
	}
	if err := interruptSelf(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-second:
	case <-time.After(5 * time.Second):
		t.Fatal("the second interrupt was not seen")
	}
}

func TestDyingExitsOnlyWithoutAnInterrupt(t *testing.T) {
	var exits []int
	exit := func(code int) { exits = append(exits, code) }
	dieBy(func() error { return nil }, exit)
	if len(exits) != 0 {
		t.Errorf("interrupted: exits %v, want none", exits)
	}
	dieBy(func() error { return errors.New("not supported") }, exit)
	if len(exits) != 1 || exits[0] != clierr.General {
		t.Errorf("cannot be interrupted: exits %v, want %d", exits, clierr.General)
	}
}

// Whoever started wink sees that an interrupt ended it, also while wink was catching interrupts.
func TestDyingIsByInterrupt(t *testing.T) {
	if os.Getenv("WINK_HELPER") == "die" {
		_, stop := interruptible(context.Background(), func() {})
		defer stop()
		die()
		time.Sleep(10 * time.Second)
		return
	}
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot interrupt itself on Windows")
	}
	if signal.Ignored(os.Interrupt) {
		t.Skip("interrupts are ignored here, and so in what this test starts")
	}
	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDyingIsByInterrupt$") //nolint:gosec // the test binary
	command.Env = append(os.Environ(), "WINK_HELPER=die")
	var failed *exec.ExitError
	if err := command.Run(); !errors.As(err, &failed) || failed.ExitCode() != -1 || failed.String() != "signal: interrupt" {
		t.Errorf("ended with %v, want signal: interrupt", err)
	}
}
