package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/version"
)

// loginAdvice is the command that logs in to the profile of this run.
func loginAdvice(cmd *cobra.Command) string {
	command := "wink auth login"
	if profile, _ := cmd.Flags().GetString("profile"); profile != "" {
		command += " --profile " + profile
	}
	return `run "` + command + `"`
}

func newTokenCommand(info version.Info, s *session) *cobra.Command {
	var force bool
	command := &cobra.Command{
		Use:   "token",
		Short: "Print the access token, for another tool to use",
		Args:  cobra.NoArgs,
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
	token, err := auth.NewSource(auth.SourceOptions{
		Store: store, ProfileID: settings.LoginID, API: apiOptions(cmd, info, settings.Hosts),
		Warn: func(warning string) { say(cmd, "Warning: %s", warning) },
	}).Token(cmd.Context())
	if err != nil {
		return "", err
	}
	return token, unexpired(cmd, store, settings, token)
}

// unexpired refuses a token that has run out. Only a login with nothing to refresh it with gives
// one: any other failed to refresh, and said so.
func unexpired(cmd *cobra.Command, store *credential.Store, settings config.Settings, token string) error {
	login, err := store.Load(cmd.Context(), settings.LoginID, settings.Hosts)
	if err != nil {
		return err
	}
	if login.AccessToken.Reveal() != token || login.Expiry.After(time.Now()) {
		return nil
	}
	return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: "the login has expired: " + loginAdvice(cmd)}
}
