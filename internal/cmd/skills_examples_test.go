package cmd

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/skillkit"
	"github.com/wink-travel/cli/skills"
)

// checkExample reports why a documented `wink` example would not resolve to a
// real command, flag set and argument count. It never runs the command.
func checkExample(root *cobra.Command, e skillkit.Example) error {
	cmd, rest, err := root.Find(e.Words)
	if err != nil {
		return err
	}
	if cmd == root && len(e.Words) > 0 && !strings.HasPrefix(e.Words[0], "-") {
		return fmt.Errorf("unknown command %q", e.Words[0])
	}
	cmd.InitDefaultHelpFlag()
	if err := cmd.ParseFlags(rest); err != nil {
		return fmt.Errorf("%s: %w", cmd.CommandPath(), err)
	}
	positionals := cmd.Flags().Args()
	if cmd.HasSubCommands() && len(positionals) > 0 {
		return fmt.Errorf("unknown command %q for %q", positionals[0], cmd.CommandPath())
	}
	if cmd.Args != nil {
		if err := cmd.Args(cmd, positionals); err != nil {
			return fmt.Errorf("%s: %w", cmd.CommandPath(), err)
		}
	}
	return nil
}

func exampleRoot() *cobra.Command {
	io, _, _ := testIO(true)
	return NewRootCommand(testInfo, io)
}

func ex(words ...string) skillkit.Example {
	return skillkit.Example{File: "t.md", Line: 1, Words: words}
}

func TestCheckExampleAcceptsRealCommands(t *testing.T) {
	for _, words := range [][]string{
		{"account", "list"},
		{"commands", "--search", "x", "--json"},
		{"schema", "extranet", "activity", "create"},
		{"webhooks", "list", "-o", "json", "--jq", "."},
		{"skills", "install", "--client", "all", "--scope", "project"},
		{"account", "get", "<id>", "--account", "a"},
		{"commands", "--help"},
		{"webhooks", "--help"},
	} {
		if err := checkExample(exampleRoot(), ex(words...)); err != nil {
			t.Errorf("wink %s: %v", strings.Join(words, " "), err)
		}
	}
}

func TestCheckExampleRejects(t *testing.T) {
	for name, words := range map[string][]string{
		"renamed flag":        {"skills", "install", "--clients", "all"},
		"unknown command":     {"webhooks", "lisst"},
		"unknown group":       {"nonesuch", "list"},
		"missing positional":  {"schema"},
		"too many positional": {"account", "list", "extra"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := checkExample(exampleRoot(), ex(words...)); err == nil {
				t.Errorf("wink %s: expected a failure", strings.Join(words, " "))
			}
		})
	}
}

func TestBundledSkillExamplesResolve(t *testing.T) {
	err := fs.WalkDir(skills.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		md, err := fs.ReadFile(skills.FS, path)
		if err != nil {
			return err
		}
		for _, e := range skillkit.ExtractExamples(path, md) {
			if err := checkExample(exampleRoot(), e); err != nil {
				t.Errorf("%s:%d: wink %s: %v", e.File, e.Line, strings.Join(e.Words, " "), err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
