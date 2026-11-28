// Package cmd builds the wink command tree.
package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// NewRootCommand returns the "wink" command with all of its subcommands.
func NewRootCommand(info version.Info, streams output.IO) *cobra.Command {
	root := &cobra.Command{
		Use:           "wink",
		Short:         "Command-line interface for the Wink Platform",
		Version:       info.Version,
		SilenceUsage:  true,
		SilenceErrors: true, // execute reports them
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return output.Validate(outputOptions(cmd))
		},
		RunE: showHelp,
	}
	root.SetVersionTemplate(info.String() + "\n")
	addGlobalFlags(root)
	root.AddCommand(newVersionCommand(info, streams), newExitCodesTopic())
	return root
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}

// addGlobalFlags declares the flags every command accepts. --profile, --env and --account wait for
// config and profiles (#2), --debug for the HTTP client (#3).
func addGlobalFlags(root *cobra.Command) {
	flags := root.PersistentFlags()
	flags.String("profile", "", "named configuration to use")
	flags.String("env", "", "platform environment: prod, staging or local")
	flags.String("account", "", "account (managing entity) to act on")
	flags.StringP("output", "o", "", "output format: json, yaml, table or text")
	flags.String("jq", "", "filter the output with a jq expression")
	flags.String("template", "", "format the output with a Go template")
	flags.StringSlice("columns", nil, "table columns to show, comma separated")
	flags.Bool("no-color", false, "never use colour")
	flags.Bool("debug", false, "trace requests to stderr")
}

// outputOptions reads the output flags. The flags are declared above, so reading them cannot fail.
func outputOptions(cmd *cobra.Command) output.Options {
	flags := cmd.Flags()
	format, _ := flags.GetString("output")
	jq, _ := flags.GetString("jq")
	template, _ := flags.GetString("template")
	columns, _ := flags.GetStringSlice("columns")
	noColor, _ := flags.GetBool("no-color")
	return output.Options{Format: output.Format(format), JQ: jq, Template: template, Columns: columns, NoColor: noColor}
}

// render writes a command's result as the output flags ask.
func render(cmd *cobra.Command, streams output.IO, result output.Result) error {
	streams.Out = cmd.OutOrStdout()
	return output.Render(streams, outputOptions(cmd), result)
}
