package docgen

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

const committed = "../../docs/commands"

func TestCommittedReferenceIsCurrent(t *testing.T) {
	want := Pages(Root())
	files, err := filepath.Glob(filepath.Join(committed, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, path := range files {
		got[filepath.Base(path)] = true
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		page, err := os.ReadFile(filepath.Join(committed, name)) //nolint:gosec // a page of this repository
		if err != nil {
			t.Errorf("%s is missing: run make docs", name)
		} else if !bytes.Equal(bytes.ReplaceAll(page, []byte("\r\n"), []byte("\n")), want[name]) {
			t.Errorf("%s is stale: run make docs", name)
		}
		delete(got, name)
	}
	for name := range got {
		t.Errorf("%s is of no command: run make docs", name)
	}
}

// The tree is walked here on its own, so that a command the generator skips is noticed.
func TestEveryCommandHasASection(t *testing.T) {
	root := Root()
	pages := Pages(root)
	index := string(pages[Index])
	commands := 0
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, child := range c.Commands() {
			if child.Hidden || child.Deprecated != "" {
				continue
			}
			commands++
			path := child.CommandPath()
			link := regexp.MustCompile(`\[` + "`" + regexp.QuoteMeta(path) + "`" + `\]\(([^)#]+)#`).FindStringSubmatch(index)
			if link == nil {
				t.Errorf("%s is not in the index", path)
			} else if !regexp.MustCompile(`(?m)^##? ` + regexp.QuoteMeta(path) + `$`).Match(pages[link[1]]) {
				t.Errorf("%s has no section in %s", path, link[1])
			}
			walk(child)
		}
	}
	walk(root)
	if commands < 500 {
		t.Errorf("only %d commands were walked", commands)
	}
}

func TestPagesAreReproducible(t *testing.T) {
	first, second := Pages(Root()), Pages(Root())
	if !maps.EqualFunc(first, second, bytes.Equal) {
		t.Error("two runs differ")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for name, page := range first {
		if home != "/" && bytes.Contains(page, []byte(home)) {
			t.Errorf("%s holds a path of this machine", name)
		}
	}
}

func TestIndexListsVersionOption(t *testing.T) {
	if index := Pages(Root())[Index]; !bytes.Contains(index, []byte("--version")) {
		t.Error("--version is not in the index")
	}
}

func TestPages(t *testing.T) {
	run := func(*cobra.Command, []string) {}
	root := &cobra.Command{Use: "wink"}
	root.PersistentFlags().String("profile", "", "everywhere")
	group := &cobra.Command{Use: "group", Short: "A <group> of *things*"}
	group.PersistentFlags().String("shared", "", "of the group")
	leaf := &cobra.Command{
		Use: "leaf <id>", Short: "A leaf", Long: "Long\n```\nfenced\n```", Aliases: []string{"l"}, Example: "wink group leaf 1", Run: run,
	}
	leaf.Flags().Bool("own", false, "of the leaf")
	group.AddCommand(leaf, &cobra.Command{Use: "secret", Hidden: true, Run: run}, &cobra.Command{Use: "old", Deprecated: "gone", Run: run})
	root.AddCommand(group)

	pages := Pages(root)
	page := string(pages["wink_group.md"])
	for _, want := range []string{
		"# wink group\n", "A &lt;group&gt; of \\*things\\*", "## wink group leaf\n", "wink group leaf <id> [flags]",
		"````text\nLong\n```", "Aliases:", "Examples:", "--own", "Options of its group:", "--shared",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in:\n%s", want, page)
		}
	}
	for _, unwanted := range []string{"secret", "wink group old", "--profile"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("%q in:\n%s", unwanted, page)
		}
	}
	index := string(pages[Index])
	for _, want := range []string{"--profile", "- [`wink group`](wink_group.md#wink-group)", "  - [`wink group leaf`](wink_group.md#wink-group-leaf): A leaf"} {
		if !strings.Contains(index, want) {
			t.Errorf("no %q in:\n%s", want, index)
		}
	}
}

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"gone.md": notice, "hand-written.md": "# Mine", "keep.txt": notice} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Write(dir, map[string][]byte{"new.md": []byte("new")}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := []string{"hand-written.md", "keep.txt", "new.md"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}
