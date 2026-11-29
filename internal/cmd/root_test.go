package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

var testInfo = version.Info{Version: "1.2.3", Commit: "abc", Date: "today"}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	io, out, _ := testIO(true)
	root := NewRootCommand(testInfo, io)
	root.SetOut(out)
	root.SetErr(out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestVersionCommandAndFlagPrintTheSameLine(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}} {
		out, err := run(t, args...)
		if err != nil {
			t.Fatalf("%v: unexpected error: %v", args, err)
		}
		if want := testInfo.String() + "\n"; out != want {
			t.Errorf("%v: output = %q, want %q", args, out, want)
		}
	}
}

func TestGlobalFlagsAreDeclared(t *testing.T) {
	flags := NewRootCommand(testInfo, output.IO{}).PersistentFlags()
	for _, name := range []string{"profile", "env", "account", "output", "debug", "jq", "template", "columns", "no-color"} {
		if flags.Lookup(name) == nil {
			t.Errorf("missing global flag --%s", name)
		}
	}
	if f := flags.ShorthandLookup("o"); f == nil || f.Name != "output" {
		t.Error("-o must be shorthand for --output")
	}
}

func TestNoArgumentsPrintsHelp(t *testing.T) {
	out, err := run(t)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "Usage:") {
		t.Errorf("expected help, got %q", out)
	}
}

func TestInvalidInputFails(t *testing.T) {
	for _, args := range [][]string{{"bogus"}, {"version", "extra"}, {"--nope"}} {
		if _, err := run(t, args...); err == nil {
			t.Errorf("%v: expected an error", args)
		}
	}
}
