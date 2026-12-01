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

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("genctl", flag.ContinueOnError)
	flags.SetOutput(errOut)
	specDir := flags.String("specs", "specs", "directory of the committed specs")
	outDir := flags.String("out", "internal/cmd/generated", "directory of the generated table")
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
	if err != nil {
		say(errOut, "generate: %v", err)
		return failed
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		say(out, "generate: wrote %s", name)
	}
	return 0
}
