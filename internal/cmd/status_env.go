package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// checkOne is check for the profile of this run, which a credential of the environment replaces.
func (r *statusRun) checkOne(ctx context.Context, settings config.Settings) (authStatus, error) {
	options := apiOptions(r.cmd, r.info, settings.Hosts)
	env, ok, err := r.session.envCredential(r.store, options)
	switch {
	case err != nil:
		return authStatus{}, err
	case !ok:
		return r.check(ctx, settings)
	}
	return r.checkEnv(ctx, settings, env)
}

// checkEnv finds the state of a credential of the environment. It has no stored login to read, and a
// failure of it is never advised with a login of the profile.
func (r *statusRun) checkEnv(ctx context.Context, settings config.Settings, env envCredential) (authStatus, error) {
	status := authStatus{Source: env.name, Env: settings.Env, Issuer: settings.Hosts.IAM}
	options := apiOptions(r.cmd, r.info, settings.Hosts)
	options.Tokens = env.tokens
	err := r.tried(ctx, options)
	switch {
	case env.machine != nil:
		if login, minted := env.machine.Current(); minted {
			status = status.withLogin(login)
		}
	case env.name == sourceToken:
		// Only what the token says of itself: nothing is known of when it ends.
		token, _ := env.tokens.Token(ctx)
		who := auth.IdentityOf(token)
		status.Type, status.UserID, status.Username, status.Name = "token", who.UserID, who.Username, who.FullName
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
	err = refusedEnv(env.name, err)
	status.Error = err.Error()
	return status, err
}

// refusedEnv says whose credential the platform did not accept. A refusal by the sign-in server of the
// client says so itself.
func refusedEnv(name string, err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Status != http.StatusUnauthorized || typed.Code != clierr.AuthRequired {
		return err
	}
	refused := *typed
	refused.Detail = fmt.Sprintf("the platform does not accept the credential of %s (%s)", name, typed.Error())
	return &refused
}
