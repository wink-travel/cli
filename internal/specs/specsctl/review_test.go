package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type full struct{}

func (full) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunWritesTheSummaryFileWhenItCannotPrint(t *testing.T) {
	version, broken := "1.0.0", false
	base := serve(t, &version, &broken)
	summary := filepath.Join(t.TempDir(), "s.md")
	var errOut strings.Builder
	args := []string{"fetch", "-dir", filepath.Join(t.TempDir(), "specs"), "-base", base, "-summary", summary}
	code := run(context.Background(), args, func(string) string { return "" }, full{}, io.Writer(&errOut))
	text, err := os.ReadFile(summary) //nolint:gosec // The test made it.
	if code != 1 || err != nil || !strings.Contains(string(text), "x-1.0.0") || !strings.Contains(errOut.String(), "disk full") {
		t.Errorf("%d %v %q %s", code, err, text, errOut.String())
	}
}

type regular struct{ fs.FileInfo }

func (regular) Mode() fs.FileMode { return 0 }

// "/dev/stdout" looks like a regular file when output is redirected to one, and is not a summary.
func TestRemovableLeavesDevicesAlone(t *testing.T) {
	for path, want := range map[string]bool{
		"/dev/stdout": false, "/dev/stderr": false, "/dev/fd/1": false, "/tmp/../dev/stdout": false,
		"/tmp/summary.md": true, "summary.md": true, "/devices/summary.md": true,
	} {
		if got := removable(path, regular{}); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
}

// A link to an old summary is one too.
func TestRunClearsALinkedSummary(t *testing.T) {
	version, broken := "1.0.0", false
	base := serve(t, &version, &broken)
	folder := t.TempDir()
	link := filepath.Join(folder, "s.md")
	if err := os.Symlink(filepath.Join(folder, "real.md"), link); err != nil {
		t.Skip("this system makes no links:", err)
	}
	args := []string{"fetch", "-dir", filepath.Join(t.TempDir(), "specs"), "-base", base, "-summary", link}
	ctl(args...)
	ctl(args...)
	if content, err := os.ReadFile(link); !os.IsNotExist(err) { //nolint:gosec // The test made it.
		t.Errorf("the old summary can still be read: %q %v", content, err)
	}
}

// Only an old summary is cleared away.
func TestRunRemovesOnlyAFile(t *testing.T) {
	version, broken := "1.0.0", false
	base := serve(t, &version, &broken)
	folder := t.TempDir()
	code, out, _ := ctl("fetch", "-dir", filepath.Join(t.TempDir(), "specs"), "-base", base, "-summary", folder)
	info, err := os.Stat(folder)
	if code != 1 || err != nil || !info.IsDir() || !strings.Contains(out, "x-1.0.0") {
		t.Errorf("%d %v %q", code, err, out)
	}
}
