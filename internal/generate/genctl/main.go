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

// unmappedTools is replaced in tests.
var unmappedTools = generate.Unmapped

// migration is the document of MCP tools and their commands.
func migration(specDir string) ([]byte, error) {
	operations, err := generate.Operations(specDir)
	if err != nil {
		return nil, err
	}
	unmapped, err := unmappedTools()
	if err != nil {
		return nil, err
	}
	return generate.Migration(operations, unmapped)
}

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("genctl", flag.ContinueOnError)
	flags.SetOutput(errOut)
	specDir := flags.String("specs", "specs", "directory of the committed specs")
	outDir := flags.String("out", "internal/cmd/generated", "directory of the generated table")
	docFile := flags.String("docs", "docs/mcp-migration.md", "the table of MCP tools and their commands")
	skillRef := flags.String("skill-ref", "skills/wink-cli/references/mcp-migration.md", "the same table, shipped inside the wink-cli skill")
	if err := flags.Parse(args); err != nil {
		return usage
	}
	if flags.NArg() > 0 {
		say(errOut, "unexpected argument %q", flags.Arg(0))
		return usage
	}
	files, err := generate.Files(*specDir)
	var doc []byte
	if err == nil {
		// Built before anything is written, so that a refusal leaves both outputs as they were.
		doc, err = migration(*specDir)
	}
	if err == nil {
		err = generate.Write(*outDir, files)
	}
	if err == nil {
		err = os.WriteFile(*docFile, doc, 0o644) //nolint:gosec // A document.
	}
	if err == nil {
		err = os.WriteFile(*skillRef, doc, 0o644) //nolint:gosec // A document.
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
