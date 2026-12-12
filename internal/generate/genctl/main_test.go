package main

import (
	"bytes"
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
