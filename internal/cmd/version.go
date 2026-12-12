package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

func newVersionCommand(info version.Info, s *session) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version, commit and build date",
		Args:  cobra.NoArgs,
		// It must work for someone whose config file is broken, and it has no account (#97).
		Annotations: map[string]string{settingsAnnotation: settingsOptional, accountAnnotation: accountNeverRead},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return s.render(cmd, output.Result{Data: info, Line: info.String()})
		},
	}
}
