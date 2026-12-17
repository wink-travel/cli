package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

const (
	// revokeLimit is the most a revocation is waited for: other wink processes of the profile wait
	// meanwhile.
	revokeLimit = 10 * time.Second
	// logoutRounds is how many logins of one profile are removed before giving up on one that is
	// logged in again each time.
	logoutRounds = 3
)

type logoutResult struct {
	Profile string `json:"profile"`
	// SignedOut says that a stored login was removed.
	SignedOut bool `json:"signedOut"`
	// Revoked says that the sign-in server confirmed the end of every token there was.
	Revoked bool   `json:"revoked"`
	Error   string `json:"error,omitempty"`
	// unconfirmed says that it could not be seen whether there is a newer login.
	unconfirmed bool
}

// line is the text form of the result of one profile.
func (r logoutResult) line() string {
	if r.Error != "" {
		return r.failed()
	}
	switch {
	case r.SignedOut && r.Revoked:
		return fmt.Sprintf("Signed out of profile %q and revoked its token.", r.Profile)
	case r.SignedOut:
		return fmt.Sprintf("Signed out of profile %q.", r.Profile)
	}
	return fmt.Sprintf("Profile %q was not signed in.", r.Profile)
}

// failed is the line of a logout that failed. What was revoked is said also then.
func (r logoutResult) failed() string {
	text := "Could not sign out of profile %q."
	switch {
	case r.unconfirmed && r.SignedOut:
		text = "Removed the login of profile %q, but could not check for a newer one."
	case r.SignedOut:
		text = "The login of profile %q was removed, but not everything of it."
	}
	if r.Revoked {
		text += " Its token was revoked."
	}
	return fmt.Sprintf(text, r.Profile)
}

// logoutRun is one "wink auth logout".
type logoutRun struct {
	cmd     *cobra.Command
	session *session
	info    version.Info
	store   *credential.Store
}

func newLogoutCommand(info version.Info, s *session) *cobra.Command {
	var all bool
	command := &cobra.Command{
		Use:   "logout",
		Short: "Sign out and delete the stored login",
		Args:  cobra.NoArgs,
		// It removes the login of a profile, whatever its settings resolve to.
		Annotations: map[string]string{settingsAnnotation: settingsFile},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return (&logoutRun{cmd: cmd, session: s, info: info}).run(cmd.Context(), all)
		},
	}
	command.Flags().BoolVar(&all, "all", false, "sign out of every profile")
	return command
}

// profiles are the names to sign out of. Everything is checked here, before anything is removed.
func (l *logoutRun) profiles(all bool) ([]string, error) {
	if err := refuseFlags(l.cmd, "env", "account"); err != nil {
		return nil, err
	}
	if all && l.cmd.Flags().Changed("profile") {
		return nil, clierr.Usagef("--all and --profile cannot be combined")
	}
	if err := output.Check(l.session.options(l.cmd)); err != nil {
		return nil, err
	}
	store, err := l.session.credentials(l.cmd)
	if err != nil {
		return nil, err
	}
	l.store = store
	file, err := config.Load(configPath(l.session.streams))
	if err != nil || all {
		return file.Names(), err
	}
	name, _, err := config.Selected(file, inputs(l.cmd, l.session.streams.Getenv))
	return []string{name}, err
}

func (l *logoutRun) run(ctx context.Context, all bool) error {
	names, err := l.profiles(all)
	if err != nil {
		return err
	}
	if name := envCredentialName(l.session.streams.Getenv); name != "" {
		say(l.cmd, "Warning: %s is set, and signing out does not end it: unset it in your environment.", name)
	}
	var results []logoutResult
	var failures []string
	var stopped error
	for _, name := range names {
		// An interrupt ends the profile it arrived in, and leaves the ones after it.
		if len(results) > 0 && ctx.Err() != nil {
			stopped = ctx.Err()
			break
		}
		result, err := l.profile(ctx, name)
		// After the login is gone, so that a completion during the sign-out cannot fill it again.
		if err == nil {
			forgetAccounts(l.session.streams, name)
		}
		if errors.Is(err, context.Canceled) {
			stopped = err
			break
		}
		if err != nil {
			result.Error = err.Error()
			failures = append(failures, fmt.Sprintf("profile %q: %v", name, err))
		}
		results = append(results, result)
	}
	printed := l.report(all, results)
	if printed != nil && len(failures) > 0 {
		failures = append(failures, fmt.Sprintf("the result could not be printed: %v", printed))
	}
	switch {
	case len(failures) > 0:
		return &clierr.Error{Code: clierr.General, Title: "Logout failed", Detail: strings.Join(failures, "; ")}
	case printed != nil:
		return printed
	}
	return stopped
}

func (l *logoutRun) report(all bool, results []logoutResult) error {
	switch {
	case all:
		return l.session.render(l.cmd, output.Result{Data: results})
	case len(results) == 0:
		return nil
	}
	return l.session.render(l.cmd, output.Result{Data: results[0], Line: results[0].line()})
}

// loginID is the id the login of the profile is kept under now, or "" for none.
func (l *logoutRun) loginID(name string) (string, error) {
	file, err := config.Load(configPath(l.session.streams))
	if err != nil {
		return "", err
	}
	p, _ := file.Get(name)
	return p.ID, nil
}

// relogged reports a login of the profile other than the one of id.
func (l *logoutRun) relogged(name, id string) bool {
	now, err := l.loginID(name)
	return err == nil && now != id && l.store.Stored(now)
}

// stillThere is the result when a newer login of the profile stays: nothing is claimed then. why is
// only put into words, so that an interrupt here does not pass for one that found nothing done.
func stillThere(result logoutResult, why string) (logoutResult, error) {
	result.SignedOut, result.Revoked = false, false
	return result, fmt.Errorf("a newer login of this profile remains: %s", why)
}

// profile signs out of one profile. The config file is read again after each login removed: an
// "auth login" that finished meanwhile points the profile at another one.
func (l *logoutRun) profile(ctx context.Context, name string) (logoutResult, error) {
	result := logoutResult{Profile: name}
	asked, revoked, previous := false, true, ""
	for round := 0; ; round++ {
		id, err := l.loginID(name)
		switch {
		// Only the first read failing says that nothing was done.
		case err != nil && round > 0:
			result.unconfirmed = true
			return result, fmt.Errorf("could not check whether the profile has a newer login: %w", err)
		case err != nil || id == "" || id == previous:
			result.Revoked = asked && revoked
			return result, err
		case round == logoutRounds:
			return stillThere(result, "the profile was given a new login every time one was removed: run the command again")
		}
		_, removed, err := l.store.End(ctx, id, func(login credential.Login, unread error) {
			asked = true
			revoked = l.revoke(ctx, name, login, unread) && revoked
		})
		previous = id
		result.SignedOut = result.SignedOut || removed
		result.Revoked = asked && revoked
		switch {
		case err == nil:
			continue
		// Nothing was touched while waiting for the lock of the first.
		case round == 0 && !asked && errors.Is(err, context.Canceled):
			return result, err
		case round > 0 && errors.Is(err, context.Canceled):
			return stillThere(result, "interrupted: run the command again")
		}
		why := fmt.Sprintf("%v. If anything is left of its login, %s", err, l.store.Remains(id))
		if l.relogged(name, id) {
			return stillThere(result, fmt.Sprintf("run the command again to sign out of it. Of the login before it: %s", why))
		}
		if round > 0 && !removed {
			return stillThere(result, why)
		}
		return result, errors.New(why)
	}
}

// revoke ends the login on the server it came from, and says what stays usable when it cannot.
func (l *logoutRun) revoke(ctx context.Context, name string, login credential.Login, unread error) bool {
	if unread != nil {
		say(l.cmd, "Warning: the login of profile %q could not be read, so its token was not revoked (%v).", name, unread)
		return false
	}
	if login.Kind == credential.ClientCredentials {
		say(l.cmd, "Warning: the login of profile %q is a machine client: its client secret is removed from this computer, and its access "+
			"token stays usable until it expires. To end the client itself, delete the application under My Account -> Applications.", name)
		return false
	}
	if login.RefreshToken == "" {
		say(l.cmd, "Warning: the login of profile %q has no refresh token to revoke: its access token stays usable until it expires.", name)
		return false
	}
	options := apiOptions(l.cmd, l.info, login.Hosts)
	options.Tokens, options.Timeout = api.NoToken{}, min(options.Timeout, revokeLimit)
	if err := auth.Revoke(ctx, api.New(options), login.RefreshToken); err != nil {
		say(l.cmd, "Warning: the sign-in server did not revoke the token of profile %q (%v), so this was local only. "+
			"A copy of it stays usable until it expires.", name, err)
		return false
	}
	return true
}
