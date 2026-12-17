// Command docsctl writes the command reference. "make docs" runs it.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/wink-travel/cli/internal/docgen"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("docsctl", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "docs/commands", "directory of the reference")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if err := docgen.Write(*out, docgen.Pages(docgen.Root())); err != nil {
		_, _ = fmt.Fprintln(stderr, "docsctl:", err)
		return 1
	}
	return 0
}
