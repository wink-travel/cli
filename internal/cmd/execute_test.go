package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
)

type outcome struct {
	code           int
	stdout, stderr string
}

func testIO(tty bool) (output.IO, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	return output.IO{Out: &stdout, Err: &stderr, TTY: tty, Getenv: func(string) string { return "" }}, &stdout, &stderr
}

func invoke(tty bool, args ...string) outcome {
	io, stdout, stderr := testIO(tty)
	code := Execute(testInfo, args, io)
	return outcome{code, stdout.String(), stderr.String()}
}

type parsedError struct {
	Error struct {
		Status *int   `json:"status"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
	} `json:"error"`
}

func parseError(t *testing.T, stderr string) parsedError {
	t.Helper()
	var body parsedError
	if err := json.Unmarshal([]byte(stderr), &body); err != nil {
		t.Fatalf("stderr is not a JSON error: %v: %q", err, stderr)
	}
	return body
}

func TestUsageErrorsExitTwoWithAJSONError(t *testing.T) {
	for _, args := range [][]string{
		{"bogus"}, {"--nope"}, {"version", "extra"}, {"version", "-o", "xml"},
		{"version", "--jq", ".", "--template", "x"}, {"version", "--columns", "nope"},
		{"completion", "bogus"}, {"help", "bogus"}, {"help", "version", "extra"},
		{"exit-codes", "bogus"}, {"version", "--jq", ".["},
	} {
		got := invoke(false, args...)
		if got.code != 2 || got.stdout != "" {
			t.Errorf("%v: code = %d, stdout = %q", args, got.code, got.stdout)
			continue
		}
		body := parseError(t, got.stderr)
		if body.Error.Title != "Usage error" || body.Error.Detail == "" || body.Error.Status != nil {
			t.Errorf("%v: body = %+v", args, body.Error)
		}
	}
}

func TestErrorsFollowTheOutputFormat(t *testing.T) {
	for _, args := range [][]string{{"--nope", "-o", "json"}, {"--nope", "--output=json"}, {"bogus", "-ojson"}, {"bogus", "--jq", "."}} {
		parseError(t, invoke(true, args...).stderr)
	}
	got := invoke(true, "bogus")
	if !strings.HasPrefix(got.stderr, "Error: unknown command") || !strings.Contains(got.stderr, "Run 'wink --help' for usage.") {
		t.Errorf("text error = %q", got.stderr)
	}
	if got := invoke(false, "bogus", "-o", "yaml"); !strings.HasPrefix(got.stderr, "error:\n") {
		t.Errorf("yaml error = %q", got.stderr)
	}
	if got := invoke(false, "bogus", "-o", "table"); !strings.HasPrefix(got.stderr, "Error: ") {
		t.Errorf("table error = %q", got.stderr)
	}
}

func failingWith(tty bool, err error) outcome {
	io, stdout, stderr := testIO(tty)
	root := NewRootCommand(testInfo, io)
	root.AddCommand(&cobra.Command{Use: "boom", RunE: func(*cobra.Command, []string) error { return err }})
	code := execute(context.Background(), root, []string{"boom"}, io)
	return outcome{code, stdout.String(), stderr.String()}
}

func TestCommandErrorsKeepTheirExitCode(t *testing.T) {
	got := failingWith(false, clierr.FromStatus(404, "Not Found", "no such webhook"))
	body := parseError(t, got.stderr)
	if got.code != 5 || body.Error.Status == nil || *body.Error.Status != 404 ||
		body.Error.Title != "Not Found" || body.Error.Detail != "no such webhook" {
		t.Errorf("code = %d, body = %+v", got.code, body.Error)
	}
	plain := failingWith(false, bytes.ErrTooLarge)
	if body := parseError(t, plain.stderr); plain.code != 1 || body.Error.Title != "Error" {
		t.Errorf("code = %d, body = %+v", plain.code, body.Error)
	}
}

func TestTextErrorsAreSanitized(t *testing.T) {
	got := failingWith(true, clierr.FromStatus(500, "x", "bad\x1b]0;title\x07 thing"))
	if got.code != 7 || got.stderr != "Error: bad]0;title thing\n" {
		t.Errorf("code = %d, stderr = %q", got.code, got.stderr)
	}
}

func TestAServerDetailCannotAddLinesToATextError(t *testing.T) {
	got := failingWith(true, clierr.FromStatus(500, "x", "boom\nError: forged"))
	if got.stderr != "Error: boom Error: forged\n" {
		t.Errorf("stderr = %q", got.stderr)
	}
}

// stdout and stderr are separate: "wink x | jq" still shows errors on the terminal.
func TestAJSONErrorOnATerminalIsSafeToShow(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		for _, errTTY := range []bool{true, false} {
			io, _, stderr := testIO(false)
			io.ErrTTY = errTTY
			root := NewRootCommand(testInfo, io)
			root.AddCommand(&cobra.Command{Use: "boom", RunE: func(*cobra.Command, []string) error {
				return clierr.FromStatus(500, "x", "a\u009b\u202eb")
			}})
			execute(context.Background(), root, []string{"boom", "-o", format}, io)
			if raw := strings.ContainsRune(stderr.String(), '\u202e'); raw == errTTY {
				t.Errorf("%s, stderr terminal %v: %q", format, errTTY, stderr.String())
			}
		}
	}
}

func TestVersionFollowsTheDestination(t *testing.T) {
	line := testInfo.String() + "\n"
	if got := invoke(true, "version"); got.code != 0 || got.stdout != line {
		t.Errorf("terminal: %+v", got)
	}
	var info map[string]string
	got := invoke(false, "version")
	if err := json.Unmarshal([]byte(got.stdout), &info); err != nil || got.code != 0 {
		t.Fatalf("piped: %v: %+v", err, got)
	}
	if info["version"] != "1.2.3" || info["commit"] != "abc" || info["date"] != "today" {
		t.Errorf("info = %v", info)
	}
	if got := invoke(false, "--version"); got.stdout != line {
		t.Errorf("--version = %q", got.stdout)
	}
	if got := invoke(false, "version", "--jq", ".version"); got.stdout != "1.2.3\n" {
		t.Errorf("--jq = %+v", got)
	}
	if got := invoke(false, "version", "--columns", "version,commit"); got.stdout != "KEY      VALUE\nversion  1.2.3\ncommit   abc\n" {
		t.Errorf("--columns = %+v", got)
	}
}

func TestExitCodesHelpTopic(t *testing.T) {
	if direct := invoke(false, "exit-codes"); direct.code != 0 || !strings.Contains(direct.stdout, "rate limited") {
		t.Errorf("wink exit-codes: %+v", direct)
	}
	got := invoke(false, "help", "exit-codes")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	for _, c := range clierr.Codes() {
		if !strings.Contains(got.stdout, c.Meaning) {
			t.Errorf("missing %d %q in %q", c.Code, c.Meaning, got.stdout)
		}
	}
}
