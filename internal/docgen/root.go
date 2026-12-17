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
// environment and no terminal. The version is a placeholder, without which cobra adds no --version.
func Root() *cobra.Command {
	return cmd.NewRootCommand(version.Info{Version: "dev"}, output.IO{
		In:     strings.NewReader(""),
		Out:    io.Discard,
		Err:    io.Discard,
		Getenv: func(string) string { return "" },
	})
}
