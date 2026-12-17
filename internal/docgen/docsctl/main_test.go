package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	if code := run([]string{"-out", dir}, io.Discard); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "README.md")); err != nil {
		t.Fatal(err)
	}
}

func TestRunFails(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		args []string
		code int
	}{
		"unknown flag":     {[]string{"-nope"}, 2},
		"out under a file": {[]string{"-out", filepath.Join(file, "dir")}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			if code := run(test.args, io.Discard); code != test.code {
				t.Errorf("exit %d, want %d", code, test.code)
			}
		})
	}
}
