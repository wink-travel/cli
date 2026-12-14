package docgen

import (
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/cmd"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// Root is the command tree of wink, built without anything of the machine it is built on: no
// environment, no terminal and no version.
func Root() *cobra.Command {
	return cmd.NewRootCommand(version.Info{}, output.IO{
		In:     strings.NewReader(""),
		Out:    io.Discard,
		Err:    io.Discard,
		Getenv: func(string) string { return "" },
	})
}
