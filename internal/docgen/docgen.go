// Package docgen writes the command reference in docs/commands from the command tree.
//
// Every top-level command and every command with subcommands has a page. A command without
// subcommands below the top level is a section of its parent's page. README.md is the index: the
// root command, the global options and a link to every command.
package docgen

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Index is the page that lists every command.
const Index = "README.md"

const notice = "<!-- Written by \"make docs\". Do not edit. -->\n"

// Pages returns the reference of the tree under root, keyed by file name. It depends on the tree
// alone, so the same commands always give the same bytes.
func Pages(root *cobra.Command) map[string][]byte {
	// cobra adds these only when it runs.
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	root.InitDefaultVersionFlag()

	pages := map[string]*bytes.Buffer{}
	var list strings.Builder
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, child := range children(c) {
			name := pageOf(child)
			page, ok := pages[name]
			if !ok {
				page = bytes.NewBufferString(notice + "\n[All commands](" + Index + ")\n")
				pages[name] = page
			}
			level := "##"
			if ownsPage(child) {
				level = "#"
			}
			section(page, child, level)
			depth := strings.Count(child.CommandPath(), " ") - 1
			fmt.Fprintf(&list, "%s- [`%s`](%s#%s): %s\n", strings.Repeat("  ", depth),
				child.CommandPath(), name, anchor(child), escape(child.Short))
			walk(child)
		}
	}
	walk(root)

	index := bytes.NewBufferString(notice)
	section(index, root, "#")
	fmt.Fprintf(index, "\n## Commands\n\n%s", list.String())

	pages[Index] = index
	out := map[string][]byte{}
	for name, page := range pages {
		out[name] = append(bytes.TrimRight(page.Bytes(), "\n"), '\n')
	}
	return out
}

// children are the commands below c that are documented.
func children(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range c.Commands() {
		if !child.Hidden && child.Deprecated == "" {
			out = append(out, child)
		}
	}
	return out
}

func ownsPage(c *cobra.Command) bool {
	return !c.Parent().HasParent() || len(children(c)) > 0
}

func pageOf(c *cobra.Command) string {
	if !ownsPage(c) {
		c = c.Parent()
	}
	return strings.ReplaceAll(c.CommandPath(), " ", "_") + ".md"
}

// anchor is the id GitHub gives the heading of c.
func anchor(c *cobra.Command) string {
	return strings.ReplaceAll(c.CommandPath(), " ", "-")
}

// section writes what "--help" of c tells, without the global options, which the index lists.
func section(b *bytes.Buffer, c *cobra.Command, level string) {
	// Both change what cobra reports below.
	c.InitDefaultHelpFlag()
	inherited := c.InheritedFlags()

	fmt.Fprintf(b, "\n%s %s\n\n", level, c.CommandPath())
	if c.Short != "" {
		fmt.Fprintf(b, "%s\n\n", escape(c.Short))
	}
	var usage []string
	if c.Runnable() {
		usage = append(usage, c.UseLine())
	}
	if len(children(c)) > 0 {
		usage = append(usage, c.CommandPath()+" [command]")
	}
	if len(usage) > 0 {
		block(b, "", strings.Join(usage, "\n"))
	}
	if long := strings.TrimSpace(c.Long); long != "" && long != c.Short {
		block(b, "", long)
	}
	if len(c.Aliases) > 0 {
		block(b, "Aliases:", strings.Join(c.Aliases, ", "))
	}
	if c.Example != "" {
		block(b, "Examples:", c.Example)
	}
	if !c.HasParent() {
		block(b, "Global options, which every command takes:", c.PersistentFlags().FlagUsages())
		block(b, "Options of `wink` itself:", c.LocalNonPersistentFlags().FlagUsages())
		return
	}
	block(b, "Options:", c.LocalFlags().FlagUsages())
	// Options of a group between the root and c, which the index does not list.
	global := c.Root().PersistentFlags()
	between := pflag.NewFlagSet("between", pflag.ContinueOnError)
	inherited.VisitAll(func(f *pflag.Flag) {
		if global.Lookup(f.Name) != f {
			between.AddFlag(f)
		}
	})
	block(b, "Options of its group:", between.FlagUsages())
}

// block writes text as it is, in a fence that nothing in the text can close. Empty text is left out.
func block(b *bytes.Buffer, title, text string) {
	text = strings.TrimRight(text, " \n")
	if text == "" {
		return
	}
	if title != "" {
		fmt.Fprintf(b, "%s\n\n", title)
	}
	fence := "```"
	for strings.Contains(text, fence) {
		fence += "`"
	}
	fmt.Fprintf(b, "%stext\n%s\n%s\n\n", fence, text, fence)
}

var escaper = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "&", "&amp;", "<", "&lt;", ">", "&gt;",
)

// escape keeps a line of plain text from being read as Markdown or HTML.
func escape(line string) string { return escaper.Replace(line) }

// Write writes pages into dir and removes the pages of commands that are gone. Only files that
// docsctl wrote are removed, so that a wrong directory does not lose hand-written ones.
func Write(dir string, pages map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // documentation is world readable
		return err
	}
	old, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return err
	}
	for _, path := range old {
		if _, keep := pages[filepath.Base(path)]; keep {
			continue
		}
		written, err := os.ReadFile(path) //nolint:gosec // a page in the directory asked for
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(written, []byte(strings.TrimSpace(notice))) {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for name, page := range pages {
		if err := os.WriteFile(filepath.Join(dir, name), page, 0o644); err != nil { //nolint:gosec // documentation is world readable
			return err
		}
	}
	return nil
}
