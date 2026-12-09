package cmd

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/skills"
)

const (
	exitCodesBegin = "<!-- exit-codes:begin -->"
	exitCodesEnd   = "<!-- exit-codes:end -->"
	skillPath      = "wink-cli/SKILL.md"
	skillFilePath  = "../../skills/wink-cli/SKILL.md"
)

// exitCodeBlock renders the marked table of exit codes that SKILL.md carries.
func exitCodeBlock() string {
	var b strings.Builder
	b.WriteString(exitCodesBegin + "\n\n| Code | Meaning |\n| --- | --- |\n")
	for _, c := range clierr.Codes() {
		fmt.Fprintf(&b, "| %d | %s |\n", c.Code, c.Meaning)
	}
	b.WriteString("\n" + exitCodesEnd)
	return b.String()
}

// replaceBlock swaps everything between the markers, markers included, for block.
func replaceBlock(md []byte, block string) ([]byte, error) {
	begin, end := []byte(exitCodesBegin), []byte(exitCodesEnd)
	if bytes.Count(md, begin) != 1 || bytes.Count(md, end) != 1 {
		return nil, fmt.Errorf("want exactly one %s and one %s marker", exitCodesBegin, exitCodesEnd)
	}
	i, j := bytes.Index(md, begin), bytes.Index(md, end)
	if j < i {
		return nil, fmt.Errorf("%s comes before %s", exitCodesEnd, exitCodesBegin)
	}
	out := append([]byte{}, md[:i]...)
	out = append(out, block...)
	return append(out, md[j+len(end):]...), nil
}

func TestReplaceBlock(t *testing.T) {
	block := exitCodesBegin + "\nNEW\n" + exitCodesEnd
	t.Run("replaces only between the markers", func(t *testing.T) {
		in := "before\n" + exitCodesBegin + "\nOLD\nOLD2\n" + exitCodesEnd + "\nafter\n"
		got, err := replaceBlock([]byte(in), block)
		if err != nil {
			t.Fatal(err)
		}
		if want := "before\n" + block + "\nafter\n"; string(got) != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	for name, in := range map[string]string{
		"missing begin":    "a\n" + exitCodesEnd + "\n",
		"missing end":      "a\n" + exitCodesBegin + "\n",
		"duplicate begin":  exitCodesBegin + "\n" + exitCodesBegin + "\n" + exitCodesEnd + "\n",
		"duplicate end":    exitCodesBegin + "\n" + exitCodesEnd + "\n" + exitCodesEnd + "\n",
		"end before begin": exitCodesEnd + "\n" + exitCodesBegin + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := replaceBlock([]byte(in), block); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestExitCodeBlockListsEveryCode(t *testing.T) {
	block := exitCodeBlock()
	if !strings.HasPrefix(block, exitCodesBegin+"\n") || !strings.HasSuffix(block, "\n"+exitCodesEnd) {
		t.Errorf("block is not wrapped in the markers: %q", block)
	}
	if !strings.Contains(block, "| Code | Meaning |") {
		t.Errorf("no table header: %q", block)
	}
	for _, c := range clierr.Codes() {
		if row := fmt.Sprintf("| %d | %s |", c.Code, c.Meaning); !strings.Contains(block, row) {
			t.Errorf("missing row %q", row)
		}
	}
}

func TestExitCodeBlockIsCurrent(t *testing.T) {
	current, err := skills.FS.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	want, err := replaceBlock(current, exitCodeBlock())
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(skillFilePath, want, 0o644); err != nil { //nolint:gosec // test file modes
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(current, want) {
		t.Errorf("the exit-code table in %s is stale: run go test ./internal/cmd -run ExitCodeBlock -update", skillPath)
	}
}

var (
	exitCodeMention = regexp.MustCompile(`(?i)\bexit (?:code )?(\d+)\b|\b(\d+) →`)
	exitCodesBlock  = regexp.MustCompile(`(?s)` + regexp.QuoteMeta(exitCodesBegin) + `.*?` + regexp.QuoteMeta(exitCodesEnd))
)

// unknownExitCodes returns the mentioned numbers that are not exit codes of wink.
func unknownExitCodes(text string, valid []int) []int {
	var bad []int
	for _, m := range exitCodeMention.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[1] + m[2])
		if err != nil || !slices.Contains(valid, n) {
			bad = append(bad, n)
		}
	}
	return bad
}

func realExitCodes() []int {
	var valid []int
	for _, c := range clierr.Codes() {
		valid = append(valid, c.Code)
	}
	return valid
}

func TestUnknownExitCodes(t *testing.T) {
	for _, c := range []struct {
		text string
		bad  []int
	}{
		{"on exit 3 log in again", nil},
		{"on exit code 5 stop", nil},
		{"7 → retry later", nil},
		{"on exit 9 give up", []int{9}},
		{"exit code 12 and 3 → login, 8 → x", []int{12, 8}},
		{"no codes here, 42 files", nil},
	} {
		if got := unknownExitCodes(c.text, realExitCodes()); !slices.Equal(got, c.bad) {
			t.Errorf("%q: got %v, want %v", c.text, got, c.bad)
		}
	}
}

func TestAdviceMentionsOnlyRealExitCodes(t *testing.T) {
	md, err := skills.FS.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	advice := exitCodesBlock.ReplaceAllString(string(md), "")
	if bad := unknownExitCodes(advice, realExitCodes()); len(bad) > 0 {
		t.Errorf("%s names exit codes wink does not have: %v", skillPath, bad)
	}
}
