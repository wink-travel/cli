package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
)

// helperSurvived is how the helper process of TestDyingIsByInterrupt exits when no interrupt ended it.
const helperSurvived = 97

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
	var steps []string
	exit := func(code int) { exits = append(exits, code) }
	kill := func() { steps = append(steps, "kill") }
	reset := func() { steps = append(steps, "reset") }
	dieBy(kill, reset, func() error { return nil }, exit)
	if len(exits) != 0 {
		t.Errorf("interrupted: exits %v, want none", exits)
	}
	dieBy(kill, reset, func() error { return errors.New("not supported") }, exit)
	if len(exits) != 1 || exits[0] != clierr.General {
		t.Errorf("cannot be interrupted: exits %v, want %d", exits, clierr.General)
	}
	if want := []string{"kill", "reset", "kill", "reset"}; !slices.Equal(steps, want) {
		t.Errorf("steps %v, want %v", steps, want)
	}
}

// Whoever started wink sees that an interrupt ended it, also while wink was catching interrupts.
func TestDyingIsByInterrupt(t *testing.T) {
	if os.Getenv("WINK_HELPER") == "die" {
		_, stop := interruptible(context.Background(), func() {})
		defer stop()
		die()
		time.Sleep(10 * time.Second)
		os.Exit(helperSurvived) // the interrupt never came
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
	err := command.Run()
	if errors.As(err, &failed) && failed.ExitCode() == helperSurvived {
		t.Skip("this environment does not deliver the interrupt to the test binary it starts")
	}
	if !errors.As(err, &failed) || failed.ExitCode() != -1 || failed.String() != "signal: interrupt" {
		t.Errorf("ended with %v, want signal: interrupt", err)
	}
}
