// Command wink is the command-line interface for the Wink Platform.
package main

import (
	"os"

	"github.com/wink-travel/cli/internal/cmd"
	"github.com/wink-travel/cli/internal/version"
)

func main() {
	// cobra has already written the error to stderr.
	if err := cmd.NewRootCommand(version.Get()).Execute(); err != nil {
		os.Exit(1)
	}
}
