// Package cmd builds the wink command tree.
package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// NewRootCommand returns the "wink" command with all of its subcommands.
func NewRootCommand(info version.Info, streams output.IO) *cobra.Command {
	return newRootCommand(info, streams, generated.Operations())
}

// newRootCommand is NewRootCommand with a table of platform operations.
func newRootCommand(info version.Info, streams output.IO, table []operation.Operation) *cobra.Command {
	s := &session{streams: streams}
	root := &cobra.Command{
		Use:           "wink",
		Short:         "Command-line interface for the Wink Platform",
		Version:       info.Version,
		SilenceUsage:  true,
		SilenceErrors: true, // execute reports them
		Args:          noSuchCommand,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if err := output.Validate(outputOptions(cmd)); err != nil {
				return err
			}
			if err := checkTimeout(cmd); err != nil {
				return err
			}
			if err := refuseEmptySelection(cmd); err != nil {
				return err
			}
			return s.load(cmd)
		},
		RunE: showHelp,
	}
	root.SetVersionTemplate(info.String() + "\n")
	root.SetFlagErrorFunc(flagError)
	addGlobalFlags(root)
	completeGlobalFlags(info, s, root)
	root.AddCommand(newAccountCommand(info, s), newAPICommand(info, s), newAuthCommand(info, s), newConfigCommand(s), newSkillsCommand(info, s), newVersionCommand(info, s), newExitCodesTopic())
	root.AddCommand(newCatalogCommands(s, table)...)
	root.AddCommand(newOperationCommands(info, s, table)...)
	root.AddCommand(newShortcutCommands(info, s, table)...)
	return root
}

func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}

// checkTimeout refuses a --timeout that leaves no time at all. The flag is declared on the root, so
// reading it cannot fail.
func checkTimeout(cmd *cobra.Command) error {
	if timeout, _ := cmd.Flags().GetDuration("timeout"); timeout <= 0 {
		return clierr.Usagef("--timeout must be more than zero")
	}
	return nil
}

// addGlobalFlags declares the flags every command accepts. --debug and --timeout apply to commands
// that call the platform, such as "auth login".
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
	flags.Duration("timeout", api.DefaultTimeout, "time allowed for one request, such as 30s or 2m")
	flags.Bool(yesOption, false, "say yes to the question before a command that is hard to undo")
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
