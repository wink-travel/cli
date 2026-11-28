package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

func newVersionCommand(info version.Info, streams output.IO) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version, commit and build date",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return render(cmd, streams, output.Result{Data: info, Line: info.String()})
		},
	}
}
