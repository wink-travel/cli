// Package cmd builds the wink command tree.
package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/version"
)

// NewRootCommand returns the "wink" command with all of its subcommands.
func NewRootCommand(info version.Info) *cobra.Command {
	root := &cobra.Command{
		Use:          "wink",
		Short:        "Command-line interface for the Wink Platform",
		Version:      info.Version,
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.SetVersionTemplate(info.String() + "\n")
	addGlobalFlags(root)
	root.AddCommand(newVersionCommand(info))
	return root
}

// addGlobalFlags declares the flags every command accepts. Nothing reads them yet:
// config and profiles (#2), output (#4) and tracing (#3) implement them.
func addGlobalFlags(root *cobra.Command) {
	flags := root.PersistentFlags()
	flags.String("profile", "", "named configuration to use")
	flags.String("env", "", "platform environment: prod, staging or local")
	flags.String("account", "", "account (managing entity) to act on")
	flags.StringP("output", "o", "", "output format: json, yaml, table or text")
	flags.Bool("debug", false, "trace requests to stderr")
}
