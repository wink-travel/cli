package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestPipedBinaryPrintsPlainJSON(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "wink")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil { //nolint:gosec // the path is in a test temp dir
		t.Fatalf("build: %v: %s", err, out)
	}

	env := append(append(os.Environ(), isolation(t)...), "CLICOLOR_FORCE=1")
	command := exec.CommandContext(t.Context(), binary, "version") //nolint:gosec // the binary built above
	command.Env = env
	out, err := command.Output()
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if !json.Valid(out) || strings.Contains(string(out), "\x1b") {
		t.Errorf("not plain JSON: %q", out)
	}

	// The real standard input gets as far as a command that reads it.
	command = exec.CommandContext(t.Context(), binary, "api", "/api/x", "--input", "-", "--dry-run") //nolint:gosec // the binary built above
	command.Env = env
	command.Stdin = strings.NewReader(`{"note":"from standard input"}`)
	if out, err := command.Output(); err != nil || !strings.Contains(string(out), "from standard input") {
		t.Errorf("standard input was not read: %v: %s", err, out)
	}

	command = exec.CommandContext(t.Context(), binary, "bogus") //nolint:gosec // the binary built above
	command.Env = env
	var failed *exec.ExitError
	if err := command.Run(); !errors.As(err, &failed) || failed.ExitCode() != 2 {
		t.Errorf("bogus: %v, want exit 2", err)
	}
}

// isolation is the environment that keeps wink away from the machine it is tested on: no login,
// host or setting of the person running the tests, nothing in their home directory or keychain, and no
// update notice or release lookup. Each entry is NAME=value, for a process or for t.Setenv.
func isolation(t *testing.T) []string {
	t.Helper()
	entries := []string{
		"CI=1", "WINK_NO_UPDATE_NOTIFIER=1", "WINK_INSECURE_STORAGE=1",
		"HOME=" + t.TempDir(), "USERPROFILE=" + t.TempDir(), "WINK_CONFIG_DIR=" + t.TempDir(),
	}
	for _, name := range []string{
		"WINK_ACCOUNT", "WINK_ALLOW_CUSTOM_HOSTS", "WINK_ASSUME_YES", "WINK_CLIENT_ID", "WINK_CLIENT_SECRET",
		"WINK_ENV", "WINK_OUTPUT", "WINK_PROFILE", "WINK_TOKEN",
		"WINK_API_HOST", "WINK_IAM_HOST", "WINK_INTEGRATIONS_HOST",
	} {
		entries = append(entries, name+"=")
	}
	return entries
}

// temporary is an open file that holds text.
func temporary(t *testing.T, text string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stream")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // the path is in a test temp dir
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestStandardStreams(t *testing.T) {
	in, out, errOut := temporary(t, ""), temporary(t, ""), temporary(t, "")
	for name, terminal := range map[string]*os.File{"in": in, "out": out, "err": errOut} {
		streams := standardStreams(in, out, errOut, func(fd int) bool { return fd == int(terminal.Fd()) })
		if streams.In != in || streams.Out != out || streams.Err != errOut {
			t.Error("a stream is not the file it was given")
		}
		if streams.InTTY != (name == "in") || streams.TTY != (name == "out") || streams.ErrTTY != (name == "err") {
			t.Errorf("only %s is a terminal, got in %v, out %v, err %v", name, streams.InTTY, streams.TTY, streams.ErrTTY)
		}
	}
	t.Setenv("WINK_PROFILE", "from-the-environment")
	if got := standardStreams(in, out, errOut, func(int) bool { return false }).Getenv("WINK_PROFILE"); got != "from-the-environment" {
		t.Errorf("Getenv gave %q", got)
	}
}

// runIn is run as a person without a login would see it, with every host a local address where
// nobody listens, so that no command can send anything.
// It returns the exit code, the output and the errors.
func runIn(t *testing.T, input string, terminal bool, args ...string) (int, string, string) {
	t.Helper()
	for _, entry := range isolation(t) {
		name, value, _ := strings.Cut(entry, "=")
		t.Setenv(name, value)
	}
	for _, name := range []string{"WINK_API_HOST", "WINK_IAM_HOST", "WINK_INTEGRATIONS_HOST"} {
		t.Setenv(name, "http://127.0.0.1:1")
	}
	previous := log.Writer()
	defer log.SetOutput(previous)
	out, errOut := temporary(t, ""), temporary(t, "")
	code := run(args, temporary(t, input), out, errOut, func(int) bool { return terminal })
	if log.Writer() != io.Discard {
		t.Error("the standard logger still writes")
	}
	return code, written(t, out), written(t, errOut)
}

func written(t *testing.T, file *os.File) string {
	t.Helper()
	text, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestRunReadsStandardInput(t *testing.T) {
	code, out, errOut := runIn(t, `{"note":"from standard input"}`, false, "api", "/api/x", "--input", "-", "--dry-run")
	if code != clierr.OK || !strings.Contains(out, "from standard input") {
		t.Errorf("exit %d, output %q, errors %q", code, out, errOut)
	}
}

// A destructive command is refused where nobody can be asked. At a terminal it asks, and standard
// input holds the answer: after a yes it goes on, as far as the missing login.
func TestRunKnowsWhetherSomebodyCanBeAsked(t *testing.T) {
	for name, c := range map[string]struct {
		input    string
		terminal bool
		code     int
		mentions string
	}{
		"no terminal":     {"y\n", false, clierr.Usage, "nobody can be asked"},
		"a terminal, no":  {"n\n", true, clierr.General, "nothing was sent"},
		"a terminal, yes": {"y\n", true, clierr.AuthRequired, "is not signed in"},
	} {
		code, out, errOut := runIn(t, c.input, c.terminal, "booking-engine", "checkout", "direct",
			"--redirect-url", "https://example.com", "--shopping-cart-identifier", "cart")
		if code != c.code || !strings.Contains(errOut, c.mentions) {
			t.Errorf("%s: exit %d, output %q, errors %q; want exit %d, mentioning %q", name, code, out, errOut, c.code, c.mentions)
		}
	}
}
