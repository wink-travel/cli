package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	out := filepath.Join(t.TempDir(), "generated")
	for _, c := range []struct {
		args    []string
		code    int
		mention string
	}{
		{[]string{"-nonsense"}, usage, "nonsense"},
		{[]string{"-specs", "x", "extra"}, usage, "extra"},
		{[]string{"-specs", t.TempDir(), "-out", out}, failed, "booking-engine"},
		{[]string{"-specs", "../../../specs", "-out", out, "-docs", t.TempDir()}, failed, "directory"},
		{[]string{"-specs", "../../../specs", "-out", out, "-docs", filepath.Join(t.TempDir(), "table.md")}, 0, ""},
	} {
		var stdout, stderr bytes.Buffer
		code := run(c.args, &stdout, &stderr)
		if code != c.code || code != 0 && !strings.Contains(stderr.String(), c.mention) {
			t.Errorf("%v: %d, %q %q", c.args, code, stdout.String(), stderr.String())
		}
	}
	if _, err := os.Stat(filepath.Join(out, "operations.go")); err != nil {
		t.Error(err)
	}
}

// A document that cannot be built from the specs leaves the Go table as it was.
func TestRunWritesNothingWhenTheDocumentIsRefused(t *testing.T) {
	committed := unmappedTools
	t.Cleanup(func() { unmappedTools = committed })
	// As if a tool listed as having no command had one now.
	unmappedTools = func() ([]string, error) { return []string{"shopping_cart_get"}, nil }
	out := filepath.Join(t.TempDir(), "generated")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-specs", "../../../specs", "-out", out, "-docs", filepath.Join(t.TempDir(), "table.md")}, &stdout, &stderr)
	if code != failed || !strings.Contains(stderr.String(), "shopping_cart_get") {
		t.Fatalf("%d, %q", code, stderr.String())
	}
	if _, err := os.Stat(out); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the Go table was written: %v", err)
	}
}
