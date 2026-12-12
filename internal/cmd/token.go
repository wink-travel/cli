package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/version"
)

func newTokenCommand(info version.Info, s *session) *cobra.Command {
	var force bool
	command := &cobra.Command{
		Use:   "token",
		Short: "Print the access token, for another tool to use",
		Args:  cobra.NoArgs,
		// The token belongs to the login, not to an account (#97).
		Annotations: map[string]string{accountAnnotation: accountNeverRead},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return s.printToken(cmd, info, force)
		},
	}
	command.Flags().BoolVar(&force, "force", false, "print even to a terminal")
	return command
}

// printToken writes the access token and nothing else, so no output format applies to it.
func (s *session) printToken(cmd *cobra.Command, info version.Info, force bool) error {
	if err := refuseFlags(cmd, "output", "jq", "template", "columns", "account"); err != nil {
		return err
	}
	// Before anything is read or refreshed.
	if s.streams.TTY && !force {
		return clierr.Usagef("wink does not print a token to a terminal: redirect it, or pass --force")
	}
	token, err := s.currentToken(cmd, info)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), token)
	return err
}

// currentToken is the access token of the login of this run, refreshed when needed, and never an
// expired one.
func (s *session) currentToken(cmd *cobra.Command, info version.Info) (string, error) {
	file, err := config.Load(configPath(s.streams))
	if err != nil {
		return "", err
	}
	settings, err := config.Resolve(file, inputs(cmd, s.streams.Getenv))
	if err != nil {
		return "", err
	}
	store, err := s.credentials(cmd)
	if err != nil {
		return "", err
	}
	tokens, _, err := s.tokens(cmd, store, settings, apiOptions(cmd, info, settings.Hosts))
	if err != nil {
		return "", err
	}
	// The profile's source words its own failures; the others say what is wrong with the credential.
	return tokens.Unexpired(cmd.Context())
}
