// Command genctl writes the table of operations from the specs. It is run by "make generate", and is
// not part of wink.
package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/wink-travel/cli/internal/generate"
)

const (
	failed = 1
	usage  = 2
)

// say writes a line. A message that cannot be written has nowhere else to go.
func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format+"\n", a...)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func writeMigration(specDir, path string) error {
	operations, err := generate.Operations(specDir)
	if err != nil {
		return err
	}
	unmapped, err := generate.Unmapped()
	if err != nil {
		return err
	}
	doc, err := generate.Migration(operations, unmapped)
	if err != nil {
		return err
	}
	return os.WriteFile(path, doc, 0o644) //nolint:gosec // A document.
}

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("genctl", flag.ContinueOnError)
	flags.SetOutput(errOut)
	specDir := flags.String("specs", "specs", "directory of the committed specs")
	outDir := flags.String("out", "internal/cmd/generated", "directory of the generated table")
	docFile := flags.String("docs", "docs/mcp-migration.md", "the table of MCP tools and their commands")
	if err := flags.Parse(args); err != nil {
		return usage
	}
	if flags.NArg() > 0 {
		say(errOut, "unexpected argument %q", flags.Arg(0))
		return usage
	}
	files, err := generate.Files(*specDir)
	if err == nil {
		err = generate.Write(*outDir, files)
	}
	if err == nil {
		err = writeMigration(*specDir, *docFile)
	}
	if err != nil {
		say(errOut, "generate: %v", err)
		return failed
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		say(out, "generate: wrote %s", name)
	}
	return 0
}
