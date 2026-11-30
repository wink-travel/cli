// Command specsctl keeps the committed copy of the platform's specs. It is run by "make specs" and by
// Bamboo, and is not part of wink.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/wink-travel/cli/internal/specs"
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
	os.Exit(run(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, _ func(string) string, out, errOut io.Writer) int {
	if len(args) == 0 || args[0] != "fetch" {
		say(errOut, "usage: specsctl fetch [-dir specs] [-base URL] [-summary FILE]")
		return usage
	}
	flags := flag.NewFlagSet("fetch", flag.ContinueOnError)
	flags.SetOutput(errOut)
	dir := flags.String("dir", "specs", "directory of the committed copy")
	base := flags.String("base", specs.DefaultBase, "address the specs are downloaded from")
	summary := flags.String("summary", "", "file to write the summary of changes to")
	if err := flags.Parse(args[1:]); err != nil {
		return usage
	}
	if flags.NArg() > 0 {
		say(errOut, "unexpected argument %q", flags.Arg(0))
		return usage
	}
	if err := fetch(ctx, *dir, *base, *summary, out, errOut); err != nil {
		say(errOut, "specs: %v", err)
		return failed
	}
	return 0
}

func fetch(ctx context.Context, dir, base, summaryFile string, out, errOut io.Writer) error {
	// A summary from an earlier run must not pass for this one's.
	if summaryFile != "" {
		if err := os.Remove(summaryFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	source, was, err := specs.Load(dir)
	if err != nil {
		// Fetching again puts it right.
		say(errOut, "specs: the committed copy is damaged, and is replaced: %v", err)
		source, was = specs.Source{}, nil
	}
	files, err := specs.Fetch(ctx, nil, base)
	if err != nil {
		return err
	}
	changed, err := specs.Write(dir, base, files)
	if err != nil {
		return err
	}
	version := files[0].Spec.Version
	if !changed {
		say(out, "specs: nothing changed (%s)", version)
		return nil
	}
	now := map[string]specs.Spec{}
	for _, f := range files {
		now[f.Group] = f.Spec
	}
	text := specs.Summary(source.Version, version, specs.Compare(was, now))
	// Shown first: the specs are replaced by now, and another run would not make it again.
	if _, err := io.WriteString(out, text); err != nil || summaryFile == "" {
		return err
	}
	return os.WriteFile(summaryFile, []byte(text), 0o644) //nolint:gosec // Public text.
}
