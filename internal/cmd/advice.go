package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
	// shellEnv is WINK_ENV, which "auth login" goes by unless told otherwise.
	shellEnv string
}

// adviceFor is the advice about the profile of this run, naming it when the command line did.
func (s *session) adviceFor(cmd *cobra.Command, store *credential.Store, settings config.Settings) profileAdvice {
	return profileAdvice{store: store, settings: settings, named: cmd.Flags().Changed("profile"), shellEnv: s.streams.Getenv("WINK_ENV")}
}

// command is a "wink auth" command about the profile, with any further arguments, quoted.
func (a profileAdvice) command(name string, args ...string) string {
	words := []string{"wink", "auth", name}
	if a.named {
		words = append(words, "--profile", a.settings.Profile)
	}
	return `"` + strings.Join(append(words, args...), " ") + `"`
}

// login says how to get a working login. In another environment than the profile's, logging in would
// not do: its login is not used there.
func (a profileAdvice) login() string {
	if a.settings.Env != a.settings.ProfileEnv {
		return fmt.Sprintf("profile %q is for %s: use a profile for %s", a.settings.Profile, a.settings.ProfileEnv, a.settings.Env)
	}
	if a.shellEnv != "" && a.shellEnv != a.settings.ProfileEnv {
		return "run " + a.command("login", "--env", a.settings.ProfileEnv)
	}
	return "run " + a.command("login")
}

// loginCommand is how a message names the command that logs in.
const loginCommand = `"wink auth login"`

// withProfile names the profile in a message that suggests a login without being about a missing one,
// such as a refreshed login that could not be saved, when the command line named the profile. The code
// and the cause stay as they were; any other error is returned as it is.
func (a profileAdvice) withProfile(err error) error {
	var typed *clierr.Error
	if !a.named || !errors.As(err, &typed) || !strings.Contains(err.Error(), loginCommand) {
		return err
	}
	return &clierr.Error{Code: typed.Code, Title: typed.Title, Status: typed.Status, Cause: err,
		Detail: strings.ReplaceAll(err.Error(), loginCommand, a.command("login"))}
}

// explained words a failure to use the stored login for the profile it is about. A failure it knows
// nothing about is returned as it is.
func (a profileAdvice) explained(ctx context.Context, err error) error {
	if clierr.CodeOf(err) != clierr.AuthRequired {
		return a.withProfile(err)
	}
	say := func(detail string) error {
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: detail, Cause: err}
	}
	switch {
	case errors.Is(err, auth.ErrEnded), errors.Is(err, auth.ErrExpired):
		// Only the advice is reworded: what follows it may say what is left to remove by hand.
		return say(strings.Replace(err.Error(), `run "wink auth login"`, a.login(), 1))
	case !a.store.Stored(a.settings.LoginID):
		return say(fmt.Sprintf("profile %q is not signed in: %s", a.settings.Profile, a.login()))
	}
	login, found, inspectErr := a.store.Inspect(ctx, a.settings.LoginID)
	switch {
	case inspectErr != nil:
		return a.withProfile(err)
	case !found:
		return say("the stored login cannot be read: " + a.login())
	case login.Hosts != a.settings.Hosts:
		// "auth login" does not replace such a login.
		return say(fmt.Sprintf("the login of profile %q was made against other servers (%s): use a profile for these servers, "+
			"or sign out first with %s", a.settings.Profile, login.Hosts.IAM, a.command("logout")))
	}
	return err
}
