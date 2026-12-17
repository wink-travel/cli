package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/skillkit"
)

// guides are the hand-written pages of docs/.
var guides = []string{"getting-started.md", "authentication.md", "accounts-and-profiles.md", "output-and-exit-codes.md", "agents.md"}

func readDoc(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestGuideExamplesResolve(t *testing.T) {
	for _, name := range guides {
		examples := skillkit.ExtractExamples(name, []byte(readDoc(t, filepath.Join("../../docs", name))))
		if len(examples) == 0 {
			t.Errorf("%s has no examples", name)
		}
		for _, e := range examples {
			if err := checkExample(exampleRoot(), e); err != nil {
				t.Errorf("%s:%d: wink %s: %v", e.File, e.Line, strings.Join(e.Words, " "), err)
			}
		}
	}
}

func TestGuideExitCodes(t *testing.T) {
	text := readDoc(t, "../../docs/output-and-exit-codes.md")
	rows := regexp.MustCompile(`(?m)^\| \d+ \|`).FindAllString(text, -1)
	if len(rows) != len(realExitCodes()) {
		t.Errorf("%d rows of exit codes, want %d", len(rows), len(realExitCodes()))
	}
	for _, row := range strings.Split(exitCodeBlock(), "\n") {
		if strings.HasPrefix(row, "|") && !strings.Contains(text, row) {
			t.Errorf("missing %q", row)
		}
	}
}

// Commands named in running text or in a substitution must exist too, with the options they are
// given there. Their arguments are not counted: the text often names a command without them.
func TestGuideMentionsResolve(t *testing.T) {
	mention := regexp.MustCompile("(?:`|\\$\\()(wink [^`)<\n]*[^`)< \n])")
	found := 0
	for _, name := range guides {
		for _, m := range mention.FindAllStringSubmatch(readDoc(t, filepath.Join("../../docs", name)), -1) {
			found++
			root := exampleRoot()
			root.InitDefaultHelpCmd() // cobra adds "help" only when it runs
			command, rest, err := root.Find(strings.Fields(m[1])[1:])
			if err == nil {
				command.InitDefaultHelpFlag()
				err = command.ParseFlags(rest)
			}
			if err == nil && command.HasSubCommands() && len(command.Flags().Args()) > 0 {
				err = fmt.Errorf("unknown command")
			}
			if err != nil {
				t.Errorf("%s: %s: %v", name, m[1], err)
			}
		}
	}
	if found == 0 {
		t.Error("no commands are mentioned")
	}
}

var markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// anchors are the ids GitHub gives the headings of a page.
func anchors(page string) map[string]bool {
	out := map[string]bool{}
	drop := regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	for _, line := range strings.Split(page, "\n") {
		if heading := strings.TrimLeft(line, "#"); heading != line && strings.HasPrefix(heading, " ") {
			out[strings.ReplaceAll(drop.ReplaceAllString(strings.ToLower(heading[1:]), ""), " ", "-")] = true
		}
	}
	return out
}

func TestDocumentationLinksResolve(t *testing.T) {
	pages := []string{"../../README.md"}
	for _, name := range guides {
		pages = append(pages, filepath.Join("../../docs", name))
	}
	for _, path := range pages {
		for _, m := range markdownLink.FindAllStringSubmatch(readDoc(t, path), -1) {
			if err := checkLink(t, path, m[1]); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		}
	}
}

func checkLink(t *testing.T, from, link string) error {
	t.Helper()
	if strings.Contains(link, "://") {
		return nil
	}
	file, fragment, _ := strings.Cut(link, "#")
	target := from
	if file != "" {
		target = filepath.Join(filepath.Dir(from), file)
	}
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("broken link %s", link)
	}
	if fragment != "" && !info.IsDir() && !anchors(readDoc(t, target))[fragment] {
		return fmt.Errorf("no heading for %s", link)
	}
	return nil
}
