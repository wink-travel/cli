package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
)

// newExitCodesTopic returns "wink help exit-codes". Without a Run function it is a help topic.
func newExitCodesTopic() *cobra.Command {
	var text strings.Builder
	text.WriteString("wink exits with one of these codes. Errors are written to stderr.\n\n")
	for _, c := range clierr.Codes() {
		fmt.Fprintf(&text, "  %d  %s\n", c.Code, c.Meaning)
	}
	return &cobra.Command{Use: "exit-codes", Short: "Exit codes of wink", Long: text.String()}
}
