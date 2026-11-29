//go:build unix

package credential

import (
	"context"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// A Ctrl-C is sent to the terminal's whole process group, so the keychain tool must be in its own,
// or an approved login is lost while it is being saved.
func TestTheKeychainToolDoesNotGetTheTerminalsInterrupt(t *testing.T) {
	t.Setenv("WINK_HELPER", "pgroup")
	got, err := runner(os.Args[0], "-test.run=TestHelperProcess", "--")(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	group, err := strconv.Atoi(strings.TrimSpace(strings.Split(got.stdout, "\n")[0]))
	if err != nil || group == syscall.Getpgrp() {
		t.Errorf("group %q, ours %d", got.stdout, syscall.Getpgrp())
	}
}
