package cmd

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/browser"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

const profilePath = "/api/profile"

// loginRun is one "wink auth login".
type loginRun struct {
	cmd     *cobra.Command
	session *session
	info    version.Info
	options loginOptions

	in    config.Inputs
	store *credential.Store
	plan  loginPlan
	// previous is the login this one replaces, when there is one.
	previous    credential.Login
	hasPrevious bool
	// clientID and clientSecret are those of the machine client, with --client-credentials.
	clientID     string
	clientSecret credential.Secret
}

func cancelled() error {
	return &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "login cancelled"}
}

func (l *loginRun) run(ctx context.Context) error {
	if err := l.prepare(ctx); err != nil {
		return interrupted(ctx, err)
	}
	tokens, err := l.authorize(ctx)
	if err != nil {
		return interrupted(ctx, err)
	}
	// The platform has given the tokens out; the first interrupt must not lose them.
	profileID, err := l.commit(context.WithoutCancel(ctx), tokens)
	if err != nil {
		return err
	}
	// Said before anything else can fail: whoever the browser was signed in as is who this is.
	l.announce(tokens)
	l.actsAs(tokens)
	l.warnShadowed()
	if err := l.confirm(ctx, tokens); err != nil {
		return err
	}
	return l.report(tokens, profileID)
}

// interrupted names an error that is really the person's own interrupt.
func interrupted(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return cancelled()
	}
	return err
}

// prepare settles everything that can be settled before a person is asked to approve.
func (l *loginRun) prepare(ctx context.Context) error {
	// Output that cannot be produced is refused now: the login changes the profile, and a script takes a
	// failed command to mean that nothing changed.
	if err := output.Check(l.session.options(l.cmd)); err != nil {
		return err
	}
	if err := refuseFlags(l.cmd, "account"); err != nil {
		return err
	}
	if err := l.readClient(); err != nil {
		return err
	}
	store, err := l.session.credentials(l.cmd)
	if err != nil {
		return err
	}
	if l.options.insecureStorage {
		store = store.Insecure()
	}
	l.store, l.in = store, inputs(l.cmd, l.session.streams.Getenv)
	file, err := config.Load(configPath(l.session.streams))
	if err != nil {
		return err
	}
	if l.plan, err = planLogin(ctx, file, l.in, store); err != nil {
		return err
	}
	if !l.options.allowCustomHosts {
		if err := checkCustomHosts(l.plan.settings.Hosts); err != nil {
			return err
		}
	}
	if l.previous, l.hasPrevious, err = store.Inspect(ctx, l.plan.stored.ID); err != nil {
		return uncheckable(l.plan.name, l.plan.stored.ID, err, store)
	}
	if l.hasPrevious && l.previous.Hosts != l.plan.settings.Hosts {
		return clierr.Usagef("profile %q holds a login for other servers (%s): use another profile, or %s",
			l.plan.name, l.previous.Hosts.IAM, store.Remains(l.plan.stored.ID))
	}
	// Every login writes a new id to the profile, so that has to be possible too.
	if err := config.CheckWritable(configPath(l.session.streams)); err != nil {
		return err
	}
	return store.Probe(ctx)
}

func (l *loginRun) client(tokens api.TokenSource) *api.Client {
	options := apiOptions(l.cmd, l.info, l.plan.settings.Hosts)
	options.Tokens = tokens
	return api.New(options)
}

func (l *loginRun) scopes() ([]string, error) {
	if !l.cmd.Flags().Changed("scopes") {
		return auth.DefaultScopes(), nil
	}
	scopes, droppedOpenID, err := auth.CleanScopes(l.options.scopes)
	if droppedOpenID {
		say(l.cmd, "Warning: openid is left out: a device login has no id token.")
	}
	return scopes, err
}

// authorize gets a code, shows it and waits for the person.
func (l *loginRun) authorize(ctx context.Context) (auth.Tokens, error) {
	if l.options.clientCredentials {
		return l.mint(ctx)
	}
	scopes, err := l.scopes()
	if err != nil {
		return auth.Tokens{}, err
	}
	client := l.client(api.NoToken{})
	code, err := auth.RequestCode(ctx, client, l.plan.settings.Hosts.IAM, scopes)
	if err != nil {
		return auth.Tokens{}, err
	}
	if err := l.show(code); err != nil {
		return auth.Tokens{}, err
	}
	tokens, err := auth.Poll(ctx, client, code, loginClock)
	// A server may leave the scopes out when they are the ones asked for.
	if err == nil && len(tokens.Scopes) == 0 {
		tokens.Scopes = scopes
	}
	return tokens, err
}

// show tells the person, or the agent that has to tell them, where to approve.
func (l *loginRun) show(code auth.Code) error {
	// wink is interactive when someone can read its messages as they come.
	if !l.session.streams.ErrTTY {
		line, err := json.Marshal(map[string]any{
			"user_code": code.UserCode, "verification_uri": code.VerificationURI,
			"verification_uri_complete": code.VerificationURIComplete, "expires_in": int(code.ExpiresIn / time.Second),
		})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(l.cmd.ErrOrStderr(), "%s\n", line)
		return err
	}
	if l.open(code) {
		// The address the browser was given holds the code, so nobody is asked to type it.
		say(l.cmd, "Opening your browser to approve the login (code %s).", code.UserCode)
		say(l.cmd, "If it does not open, go to %s and enter the code.", code.VerificationURI)
	} else {
		say(l.cmd, "To log in, open %s and enter the code %s", code.VerificationURI, code.UserCode)
	}
	say(l.cmd, "Waiting for the approval...")
	return nil
}

// open starts a browser on the approval page, when one is wanted, and reports whether it did.
func (l *loginRun) open(code auth.Code) bool {
	if _, _, wanted := browser.Command(runtime.GOOS, lookupEnv, code.VerificationURIComplete); !wanted || l.options.noBrowser {
		return false
	}
	if err := browser.Open(runtime.GOOS, lookupEnv, code.VerificationURIComplete, openBrowser); err != nil {
		say(l.cmd, "Could not open a browser: %v", err)
		return false
	}
	return true
}

// commit saves the login and then the profile, so that a profile never changes for a login that was
// not kept. The login goes under a new id, which the profile is then pointed at, so that the old one
// stays whole until the new one has taken its place. It returns the new id.
func (l *loginRun) commit(ctx context.Context, tokens auth.Tokens) (string, error) {
	id := config.NewID()
	login := credential.Login{
		Kind: credential.Device, AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken,
		Expiry: tokens.Expiry, Scopes: tokens.Scopes, Hosts: l.plan.settings.Hosts,
	}
	if l.options.clientCredentials {
		login.Kind, login.ClientID, login.ClientSecret = credential.ClientCredentials, l.clientID, l.clientSecret
	}
	if err := l.store.Save(ctx, id, login); err != nil {
		return "", err
	}
	err := config.Update(configPath(l.session.streams), func(f config.File) (config.File, error) {
		p, ok := f.Get(l.plan.name)
		if !ok || !l.plan.stillAllowed(p, l.store) {
			return f, &clierr.Error{Code: clierr.General, Title: "Login failed", Detail: fmt.Sprintf(
				"profile %q was changed while you were approving, so the login was not kept: run the command again", l.plan.name)}
		}
		p.ID = id
		if l.plan.claim {
			p.Env = l.plan.settings.Env
		}
		return f.WithProfile(l.plan.name, p), nil
	})
	if err != nil {
		l.remove(ctx, id)
		return "", err
	}
	// Whoever signed in before is not offered to the one who signed in now.
	forgetAccounts(l.session.streams, l.plan.name)
	if l.plan.stored.ID != "" {
		l.remove(ctx, l.plan.stored.ID)
	}
	if l.session.streams.Getenv("WINK_API_HOST")+l.session.streams.Getenv("WINK_INTEGRATIONS_HOST")+l.session.streams.Getenv("WINK_IAM_HOST") != "" {
		say(l.cmd, "Hosts given by environment variable are not saved in the profile: later commands need the same variables.")
	}
	return id, nil
}

// remove deletes a login no profile points at, saying what is left if it cannot.
func (l *loginRun) remove(ctx context.Context, id string) {
	if err := l.store.Delete(ctx, id); err != nil {
		say(l.cmd, "Warning: %v. If anything is left of the login, %s.", err, l.store.Remains(id))
	}
}

// fixed gives the new token, and has none to replace it with.
type fixed struct{ token credential.Secret }

func (f fixed) Token(context.Context) (string, error)         { return f.token.Reveal(), nil }
func (fixed) Refresh(context.Context, string) (string, error) { return "", nil }

// confirm tries the new token. A user without a profile record is answered 404, which still means
// the token was accepted.
func (l *loginRun) confirm(ctx context.Context, tokens auth.Tokens) error {
	_, err := l.client(fixed{tokens.AccessToken}).Do(ctx, api.Request{Path: profilePath})
	var typed *clierr.Error
	switch {
	case err == nil, errors.As(err, &typed) && typed.Status == http.StatusNotFound:
		return nil
	case ctx.Err() != nil:
		return &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "interrupted: the login was saved but not checked"}
	case typed == nil:
		return fmt.Errorf("the login was saved, but could not be checked: %w", err)
	}
	failed := *typed
	// Only these say anything about the login itself.
	why := "could not check it"
	if typed.Status == http.StatusUnauthorized || typed.Status == http.StatusForbidden {
		why = "the platform did not accept a request with it"
	}
	failed.Detail = "the login was saved, but " + why + ": " + typed.Error()
	return &failed
}

type loginResult struct {
	UserID    string   `json:"userId"`
	Username  string   `json:"username"`
	Name      string   `json:"name"`
	Profile   string   `json:"profile"`
	Env       string   `json:"env"`
	Scopes    []string `json:"scopes"`
	ExpiresAt string   `json:"expiresAt"`
	Storage   string   `json:"storage"`
}

func nameOf(who auth.Identity) string {
	return cmp.Or(who.FullName, who.Username, "an unknown user")
}

// describe is the name with the username after it, when that adds anything.
func describe(who auth.Identity) string {
	name := nameOf(who)
	if who.Username == "" || who.Username == name {
		return name
	}
	return name + " (" + who.Username + ")"
}

// announce says plainly who signed in, and when the profile has changed hands. The platform may
// approve a request without asking, for whoever the browser was.
func (l *loginRun) announce(tokens auth.Tokens) {
	who := auth.IdentityOf(tokens.AccessToken.Reveal())
	say(l.cmd, "Signed in as %s.", describe(who))
	if !l.hasPrevious {
		return
	}
	before := auth.IdentityOf(l.previous.AccessToken.Reveal())
	if before.UserID == "" || before.UserID == who.UserID {
		return
	}
	kept := ""
	if account := l.plan.stored.Account; account != "" {
		kept = "; its account setting " + account + " was kept"
	}
	say(l.cmd, "Warning: this profile was logged in as %s, and is now %s%s.", nameOf(before), nameOf(who), kept)
}

// report prints the result.
func (l *loginRun) report(tokens auth.Tokens, profileID string) error {
	who := auth.IdentityOf(tokens.AccessToken.Reveal())
	line := fmt.Sprintf("Logged in as %s on %s.", describe(who), l.plan.settings.Env)
	// Where the name has just been said on the same terminal, it is not said again.
	if l.session.streams.TTY && l.session.streams.ErrTTY {
		line = fmt.Sprintf("Logged in on %s.", l.plan.settings.Env)
	}
	return l.session.render(l.cmd, output.Result{
		Data: loginResult{
			UserID: who.UserID, Username: who.Username, Name: who.FullName, Profile: l.plan.name, Env: l.plan.settings.Env,
			Scopes: append([]string{}, tokens.Scopes...), ExpiresAt: tokens.Expiry.UTC().Format(time.RFC3339),
			Storage: l.store.Protection(profileID),
		},
		Line: line,
	})
}
