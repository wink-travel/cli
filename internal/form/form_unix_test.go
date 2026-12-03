//go:build unix

package form

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFIFOIsRefusedWithoutBlocking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skip("no FIFO here")
	}
	done := make(chan error, 1)
	go func() { _, err := Build([]Part{{Name: "f", Path: path, File: true}}, MaxBody); done <- err }()
	select {
	case err := <-done:
		usage(t, err, "not a regular file", "")
	case <-time.After(5 * time.Second):
		t.Fatal("Build blocked on a FIFO")
	}
}

func TestNameWithControlCharacterIsRefused(t *testing.T) {
	dir := t.TempDir()
	p := put(t, dir, "bad\nname.txt", []byte("x"))
	_, err := Build([]Part{{Name: "f", Path: p, File: true}}, MaxBody)
	usage(t, err, "control character", "")
}

// A file that is swapped for a pipe after the check is refused, and does not block the open.
func TestFileSwappedForAFIFOAfterTheCheckIsRefused(t *testing.T) {
	dir := t.TempDir()
	path := put(t, dir, "swap.txt", []byte("x"))
	swap := func() {
		_ = os.Remove(path)
		_ = syscall.Mkfifo(path, 0o600)
	}
	done := make(chan error, 1)
	go func() { _, err := build([]Part{{Name: "f", Path: path, File: true}}, MaxBody, swap); done <- err }()
	select {
	case err := <-done:
		usage(t, err, "not a regular file", "")
	case <-time.After(5 * time.Second):
		t.Fatal("build blocked on a pipe that replaced the file")
	}
}
