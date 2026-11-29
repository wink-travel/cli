package main

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestTheFirstInterruptCancels(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot interrupt itself on Windows")
	}
	second := make(chan struct{})
	ctx, stop := interruptible(context.Background(), func() { close(second) })
	defer stop()
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(os.Interrupt); err != nil {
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
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case <-second:
	case <-time.After(5 * time.Second):
		t.Fatal("the second interrupt was not seen")
	}
}
