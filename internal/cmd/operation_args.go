package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
)

// takes checks the number of arguments. A message never repeats a word, because a word left over
// is usually part of a value that was not quoted, such as a body or a secret.
func takes(least, most int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) >= least && len(args) <= most {
			return nil
		}
		return clierr.Usagef("%s was given %d arguments where it takes %s: a value with spaces must be quoted, "+
			"and a true or false option is written --flag=false", cmd.CommandPath(), len(args), count(least, most))
	}
}

func count(least, most int) string {
	switch {
	case most == 0:
		return "none"
	case least == most:
		return "one"
	}
	return "at most one"
}
