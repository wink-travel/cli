package cmd

import (
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/wink-travel/cli/internal/clierr"
)

// A word that does not belong where it stands, or an option that is not one, is often a part of a
// value that was not quoted, such as a body or a token. Messages about them say what is wrong without
// repeating it, unless it is a typo of a name that exists.

// takes checks the number of arguments of a command.
func takes(least, most int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) >= least && len(args) <= most {
			return nil
		}
		hint := "a value with spaces must be quoted"
		if len(args) < least {
			hint = "see \"" + cmd.CommandPath() + " --help\""
		} else if hasBooleanOption(cmd) {
			hint += ", and a true or false option is written --flag=false"
		}
		return clierr.Usagef("%s takes %s but was given %d: %s", cmd.CommandPath(), wanted(least, most), len(args), hint)
	}
}

func hasBooleanOption(cmd *cobra.Command) bool {
	found := false
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) { found = found || f.Value.Type() == "bool" && f.Name != "help" })
	return found
}

func wanted(least, most int) string {
	switch {
	case most == 0:
		return "no arguments"
	case least == most:
		return "one argument"
	}
	return "at most one argument"
}

// noSuch is the error of a word that names no command or help topic of cmd. The word is shown when
// it is a typo of one that exists, and then a suggestion goes with it.
func noSuch(cmd *cobra.Command, words []string, what string) error {
	path := cmd.CommandPath()
	// cobra looks at this setting, and only sets it itself when it looks for suggestions.
	if was := cmd.SuggestionsMinimumDistance; was <= 0 {
		cmd.SuggestionsMinimumDistance = 2
		defer func() { cmd.SuggestionsMinimumDistance = was }()
	}
	if len(words) > 0 {
		if near := cmd.SuggestionsFor(words[0]); len(near) > 0 {
			return clierr.Usagef("unknown %s %q for %q; did you mean %s?", what, words[0], path, strings.Join(near, " or "))
		}
	}
	return clierr.Usagef("unknown %s for %q: see %q, and quote a value that holds spaces", what, path, path+" --help")
}

// noSuchCommand is the check of a command that has only subcommands.
func noSuchCommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return noSuch(cmd, args, "command")
}

var (
	unknownFlag = regexp.MustCompile(`^unknown flag: (--[a-z][a-z0-9-]*)$`)
	badValue    = regexp.MustCompile(`^invalid argument .* for "(?:-[A-Za-z], )?(--?[A-Za-z][A-Za-z0-9-]*)" flag`)
	needsValue  = regexp.MustCompile(`^flag needs an argument: (--?[A-Za-z][A-Za-z0-9-]*|'.' in -.)$`)
)

// flagError words a failure to read an option. pflag quotes what was typed, which may be a value.
// An unknown option that is written like an option name is still shown, so that a typo is helped: a
// value that looks like one, such as a lowercase token after a forgotten flag, is shown too.
func flagError(_ *cobra.Command, err error) error {
	text := err.Error()
	switch match := unknownFlag.FindStringSubmatch(text); {
	case match != nil:
		return clierr.Usagef("unknown flag: %s", match[1])
	case needsValue.MatchString(text):
		return clierr.Usagef("%s", text)
	}
	if match := badValue.FindStringSubmatch(text); match != nil {
		return clierr.Usagef("%s has a value of the wrong kind: see --help", match[1])
	}
	return clierr.Usagef("an option is not recognised: write --name value or --name=value, and quote a value that holds spaces")
}
