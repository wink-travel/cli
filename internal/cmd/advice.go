package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

// profileAdvice words what to do about the login of one profile.
type profileAdvice struct {
	store    *credential.Store
	settings config.Settings
	// named says that a command has to name the profile to act on it.
	named bool
}

// adviceFor is the advice about the profile of this run, naming it when the command line did.
func adviceFor(cmd *cobra.Command, store *credential.Store, settings config.Settings) profileAdvice {
	return profileAdvice{store: store, settings: settings, named: cmd.Flags().Changed("profile")}
}

// command is a "wink auth" command about the profile, quoted.
func (a profileAdvice) command(name string) string {
	command := "wink auth " + name
	if a.named {
		command += " --profile " + a.settings.Profile
	}
	return `"` + command + `"`
}

// login says how to get a working login. In another environment than the profile's, logging in would
// not do: its login is not used there.
func (a profileAdvice) login() string {
	if a.settings.Env != a.settings.ProfileEnv {
		return fmt.Sprintf("profile %q is for %s: use a profile for %s", a.settings.Profile, a.settings.ProfileEnv, a.settings.Env)
	}
	return "run " + a.command("login")
}

// explained words a failure to use the stored login for the profile it is about. A failure it knows
// nothing about is returned as it is.
func (a profileAdvice) explained(ctx context.Context, err error) error {
	if clierr.CodeOf(err) != clierr.AuthRequired {
		return err
	}
	say := func(detail string) error {
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: detail, Cause: err}
	}
	switch {
	case errors.Is(err, auth.ErrEnded):
		return say("the login has ended: " + a.login())
	case errors.Is(err, auth.ErrExpired):
		return say("the login has expired: " + a.login())
	case !a.store.Stored(a.settings.LoginID):
		return say(fmt.Sprintf("profile %q is not signed in: %s", a.settings.Profile, a.login()))
	}
	login, found, inspectErr := a.store.Inspect(ctx, a.settings.LoginID)
	switch {
	case inspectErr != nil:
		return err
	case !found:
		return say("the stored login cannot be read: " + a.login())
	case login.Hosts != a.settings.Hosts:
		// "auth login" does not replace such a login.
		return say(fmt.Sprintf("the login of profile %q was made against other servers (%s): use a profile for these servers, "+
			"or sign out first with %s", a.settings.Profile, login.Hosts.IAM, a.command("logout")))
	}
	return err
}
