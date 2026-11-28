package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/version"
)

func newVersionCommand(info version.Info) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version, commit and build date",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), info)
			return err
		},
	}
}
