// Package fsutil holds the file handling that keeps wink's own files private and whole.
package fsutil

import (
	"errors"
	"io/fs"
	"syscall"
	"time"
)

const (
	busyTimeout = 2 * time.Second
	busyRetry   = 5 * time.Millisecond
	// sharingViolation is the Windows error for a file another process holds open.
	sharingViolation = syscall.Errno(32)
)

// whileBusy runs op again for up to limit while Windows refuses it because another process has the
// file open: reading and renaming over a file can collide there. Elsewhere op runs once.
func whileBusy(goos string, limit time.Duration, op func() error) error {
	deadline := time.Now().Add(limit)
	for {
		err := op()
		busy := errors.Is(err, fs.ErrPermission) || errors.Is(err, sharingViolation)
		if goos != "windows" || !busy || time.Now().After(deadline) {
			return err
		}
		time.Sleep(busyRetry)
	}
}
