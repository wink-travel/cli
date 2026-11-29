//go:build unix

package browser

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A browser that wink started must survive a Ctrl-C aimed at wink.
func TestTheBrowserDoesNotGetTheTerminalsInterrupt(t *testing.T) {
	file := filepath.Join(t.TempDir(), "group")
	t.Setenv("WINK_HELPER_FILE", file)
	if err := Start(os.Args[0], "-test.run=TestHelperProcess"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		content, err := os.ReadFile(file) //nolint:gosec // test file
		if group, convErr := strconv.Atoi(strings.TrimSpace(string(content))); err == nil && convErr == nil {
			if group == syscall.Getpgrp() {
				t.Errorf("the browser shares wink's process group %d", group)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the helper did not report")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestHelperProcess(_ *testing.T) {
	if file := os.Getenv("WINK_HELPER_FILE"); file != "" {
		_ = os.WriteFile(file, []byte(strconv.Itoa(syscall.Getpgrp())+"\n"), 0o600) //nolint:gosec // test file
		os.Exit(0)
	}
}
