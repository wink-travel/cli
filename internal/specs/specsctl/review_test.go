package main

import (
	"context"
	"errors"
	"io"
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
