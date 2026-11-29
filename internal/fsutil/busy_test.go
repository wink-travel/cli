package fsutil

import (
	"errors"
	"io/fs"
	"syscall"
	"testing"
	"time"
)

// Windows refuses to rename over, or to open, a file another process has in its hands.
func TestWhileBusy(t *testing.T) {
	const sharingViolation = syscall.Errno(32)
	other := errors.New("disk full")
	tests := []struct {
		name, goos string
		failures   int
		err        error
		calls      int
		ok         bool
	}{
		{"access denied on windows", "windows", 2, &fs.PathError{Op: "rename", Err: fs.ErrPermission}, 3, true},
		{"sharing violation on windows", "windows", 1, &fs.PathError{Op: "open", Err: sharingViolation}, 2, true},
		{"another error", "windows", 1, other, 1, false},
		{"not windows", "linux", 1, fs.ErrPermission, 1, false},
		{"success", "windows", 0, nil, 1, true},
	}
	for _, tt := range tests {
		calls := 0
		err := whileBusy(tt.goos, time.Second, func() error {
			if calls++; calls <= tt.failures {
				return tt.err
			}
			return nil
		})
		if calls != tt.calls || (err == nil) != tt.ok {
			t.Errorf("%s: %d calls, %v", tt.name, calls, err)
		}
	}
}

func TestWhileBusyGivesUp(t *testing.T) {
	calls := 0
	err := whileBusy("windows", 20*time.Millisecond, func() error { calls++; return fs.ErrPermission })
	if !errors.Is(err, fs.ErrPermission) || calls < 2 {
		t.Errorf("%d calls, %v", calls, err)
	}
}
