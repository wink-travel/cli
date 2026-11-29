package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPipedBinaryPrintsPlainJSON(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "wink")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil { //nolint:gosec // the path is in a test temp dir
		t.Fatalf("build: %v: %s", err, out)
	}

	command := exec.CommandContext(t.Context(), binary, "version") //nolint:gosec // the binary built above
	command.Env = append(os.Environ(), "CLICOLOR_FORCE=1", "WINK_CONFIG_DIR="+t.TempDir(), "WINK_OUTPUT=", "WINK_PROFILE=", "WINK_ENV=")
	out, err := command.Output()
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if !json.Valid(out) || strings.Contains(string(out), "\x1b") {
		t.Errorf("not plain JSON: %q", out)
	}

	var failed *exec.ExitError
	if err := exec.CommandContext(t.Context(), binary, "bogus").Run(); !errors.As(err, &failed) || failed.ExitCode() != 2 { //nolint:gosec // the binary built above
		t.Errorf("bogus: %v, want exit 2", err)
	}
}
