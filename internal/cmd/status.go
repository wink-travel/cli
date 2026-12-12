package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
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

// The states of a login.
const (
	stateOK        = "ok"
	stateRejected  = "rejected"
	stateUnchecked = "unchecked"
	stateSignedOut = "signed_out"
)

type authStatus struct {
	// Source is what the credential comes from: WINK_TOKEN, WINK_CLIENT_ID or the stored login of the
	// profile. The profile is not named for the first two, which no profile has a say in.
	Source    string   `json:"source"`
	Profile   string   `json:"profile,omitempty"`
	Env       string   `json:"env"`
	Issuer    string   `json:"issuer,omitempty"`
	State     string   `json:"state"`
	UserID    string   `json:"userId,omitempty"`
	Username  string   `json:"username,omitempty"`
	Name      string   `json:"name,omitempty"`
	Type      string   `json:"type,omitempty"`
	Scopes    []string `json:"scopes,omitempty"`
	ExpiresAt string   `json:"expiresAt,omitempty"`
	Storage   string   `json:"storage,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// withLogin is the status with what a login says about itself.
func (a authStatus) withLogin(login credential.Login) authStatus {
	who := auth.IdentityOf(login.AccessToken.Reveal())
	a.Issuer, a.Type, a.Scopes = login.Hosts.IAM, string(login.Kind), slices.Clone(login.Scopes)
	a.UserID, a.Username, a.Name = who.UserID, who.Username, who.FullName
	if !login.Expiry.IsZero() {
		a.ExpiresAt = login.Expiry.UTC().Format(time.RFC3339)
	}
	return a
}

// statusRun is one "wink auth status".
type statusRun struct {
	cmd     *cobra.Command
	session *session
	info    version.Info
	store   *credential.Store
	file    config.File
	all     bool
}

func newStatusCommand(info version.Info, s *session) *cobra.Command {
	var all bool
	command := &cobra.Command{
		Use:   "status",
		Short: "Show who is signed in, and check that the login works",
		Args:  cobra.NoArgs,
		// With --all it resolves every profile, whatever the selected one holds. It says who is signed
		// in, which no account has a say in (#97).
		Annotations: map[string]string{settingsAnnotation: settingsFile, accountAnnotation: accountNeverRead},
		RunE: func(cmd *cobra.Command, _ []string) error {
			run := &statusRun{cmd: cmd, session: s, info: info, all: all}
			if err := run.prepare(); err != nil {
				return err
			}
			if all {
				return run.every(cmd.Context())
			}
			return run.one(cmd.Context())
		},
	}
	command.Flags().BoolVar(&all, "all", false, "show every profile")
	return command
}

func (r *statusRun) prepare() error {
	if err := refuseFlags(r.cmd, "account"); err != nil {
		return err
	}
	if r.all {
		if err := refuseFlags(r.cmd, "env"); err != nil {
			return err
		}
		if r.cmd.Flags().Changed("profile") {
			return clierr.Usagef("--all and --profile cannot be combined")
		}
	}
	// Checking may refresh the login, so a filter that cannot work is found first.
	if err := output.Check(r.session.options(r.cmd)); err != nil {
		return err
	}
	var err error
	if r.store, err = r.session.credentials(r.cmd); err != nil {
		return err
	}
	r.file, err = config.Load(configPath(r.session.streams))
	return err
}

func (r *statusRun) one(ctx context.Context) error {
	settings, err := config.Resolve(r.file, inputs(r.cmd, r.session.streams.Getenv))
	if err != nil {
		return err
	}
	status, failure := r.checkOne(ctx, settings)
	// An interrupt says nothing about the login, however far the check got.
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// With nothing stored there is nothing to show.
	if status.State == stateSignedOut {
		return failure
	}
	if err := r.session.render(r.cmd, output.Result{Data: status}); err != nil {
		return err
	}
	return failure
}

// ownSettings are the settings of a profile as it is, whatever the environment of the shell chooses.
// The host variables still apply.
func (r *statusRun) ownSettings(name string) (config.Settings, error) {
	getenv := func(variable string) string {
		switch variable {
		case "WINK_ENV", "WINK_PROFILE", "WINK_ACCOUNT":
			return ""
		}
		return r.session.streams.Getenv(variable)
	}
	in := inputs(r.cmd, getenv)
	in.Profile = name
	return config.Resolve(r.file, in)
}

func (r *statusRun) every(ctx context.Context) error {
	if name := envCredentialName(r.session.streams.Getenv); name != "" {
		say(r.cmd, "Warning: %s is set and replaces the stored login in every command but this: the profiles below are not what is used.", name)
	}
	var rows []authStatus
	var failures []error
	for _, name := range r.file.Names() {
		settings, err := r.ownSettings(name)
		if err != nil {
			return err
		}
		status, failure := r.check(ctx, settings)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rows, failures = append(rows, status), append(failures, failure)
	}
	if err := r.session.render(r.cmd, output.Result{Data: rows}); err != nil {
		return err
	}
	return r.verdict(rows, failures)
}

// verdict is the failure of "status --all": a rejected login first, then the first that could not be
// checked, then that nobody is signed in.
func (r *statusRun) verdict(rows []authStatus, failures []error) error {
	var rejected []string
	var unchecked error
	signedIn := false
	for i, row := range rows {
		switch row.State {
		case stateRejected:
			rejected = append(rejected, fmt.Sprintf("%q", row.Profile))
		case stateUnchecked:
			if unchecked == nil {
				unchecked = &clierr.Error{Code: clierr.CodeOf(failures[i]), Title: "Check failed",
					Detail: fmt.Sprintf("could not check profile %q: %v", row.Profile, failures[i])}
			}
		}
		signedIn = signedIn || row.State != stateSignedOut
	}
	switch {
	case len(rejected) > 0:
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in",
			Detail: "the login does not work for profile " + strings.Join(rejected, ", ")}
	case unchecked != nil:
		return unchecked
	case !signedIn:
		return r.nobody()
	}
	return nil
}

// nobody is the failure of "status --all" with no profile signed in. It advises a login of the
// active profile, or of the default one when active_profile names none.
func (r *statusRun) nobody() error {
	name := r.file.ActiveName()
	if _, ok := r.file.Get(name); !ok {
		name = config.DefaultProfile
	}
	settings, err := r.ownSettings(name)
	if err != nil {
		return err
	}
	return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in",
		Detail: "no profile is signed in: " + r.advice(settings).login()}
}

// advice is the advice about one profile. Of --all each has to be named.
func (r *statusRun) advice(settings config.Settings) profileAdvice {
	advice := r.session.adviceFor(r.cmd, r.store, settings)
	advice.named = advice.named || r.all
	return advice
}

// check finds the state of the login for the settings, and what to fail with when it is not ok.
func (r *statusRun) check(ctx context.Context, settings config.Settings) (authStatus, error) {
	status := authStatus{Source: sourceProfile, Profile: settings.Profile, Env: settings.Env}
	before, err := r.store.Load(ctx, settings.LoginID, settings.Hosts)
	// As read now: the check may end the login.
	status.Storage = r.store.Protection(settings.LoginID)
	switch {
	case err == nil:
		status = status.withLogin(before)
		err = r.confirm(ctx, settings)
		if after, loadErr := r.store.Load(ctx, settings.LoginID, settings.Hosts); loadErr == nil {
			status = status.withLogin(after)
		}
	case clierr.CodeOf(err) == clierr.AuthRequired && !r.store.Stored(settings.LoginID):
		status.State = stateSignedOut
		return status, r.advice(settings).explained(ctx, err)
	}
	switch {
	case err == nil:
		status.State = stateOK
		return status, nil
	case clierr.CodeOf(err) == clierr.AuthRequired:
		status.State = stateRejected
	default:
		status.State = stateUnchecked
	}
	err = r.advised(ctx, settings, err)
	status.Error = err.Error()
	return status, err
}

// advised adds what to do to a refusal. The platform's own does not know of wink.
func (r *statusRun) advised(ctx context.Context, settings config.Settings, err error) error {
	var typed *clierr.Error
	// A 401 of the sign-in server to a refresh is not the platform's, and keeps another code.
	if !errors.As(err, &typed) || typed.Status != http.StatusUnauthorized || typed.Code != clierr.AuthRequired {
		return r.advice(settings).explained(ctx, err)
	}
	refused := *typed
	refused.Detail = "the platform does not accept the login (" + typed.Error() + "): " + r.advice(settings).login()
	return &refused
}

// confirm tries the login, refreshing it as any request would. A user without a profile record is
// answered 404, which still means the token was accepted.
func (r *statusRun) confirm(ctx context.Context, settings config.Settings) error {
	options := apiOptions(r.cmd, r.info, settings.Hosts)
	options.Tokens = r.session.profileTokens(r.cmd, r.store, settings, options)
	return r.tried(ctx, options)
}

// tried asks the platform for the profile of the user, which any token it accepts may do. A user
// without a profile record is answered 404, which still means the token was accepted.
func (r *statusRun) tried(ctx context.Context, options api.Options) error {
	response, err := api.New(options).Do(ctx, api.Request{Path: profilePath})
	// Only the platform's own answer: a refresh that failed keeps the status of the sign-in server.
	if response != nil && response.Status == http.StatusNotFound {
		return nil
	}
	return err
}
