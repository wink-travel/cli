package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
)

type selectedAccount struct {
	account.Account
	Profile string `json:"profile"`
}

// selection is one "wink account select": where the choice goes, as it was when the command began.
type selection struct {
	name   string
	before config.Profile
}

// selectionOf finds the profile the choice is for.
func (a accountCommands) selectionOf(cmd *cobra.Command, file config.File) (selection, error) {
	name, before, err := config.Selected(file, inputs(cmd, a.session.streams.Getenv))
	return selection{name, before}, err
}

// request is a "select" that may go ahead: what was given, where it goes and how to ask.
type request struct {
	value  string
	chosen selection
	client *api.Client
	// variableErr says why commands that read WINK_ACCOUNT will fail, if they will.
	variableErr error
}

// prepare refuses, before anything is sent, what would store something other than what was asked.
func (a accountCommands) prepare(cmd *cobra.Command, args []string) (request, error) {
	var r request
	if err := refuseFlags(cmd, "account"); err != nil {
		return r, err
	}
	var err error
	if len(args) == 1 {
		if r.value, err = named(cmd, args[0]); err != nil {
			return r, err
		}
	}
	// One reading gives the profile to write and the login that confirms access.
	file, err := config.Load(configPath(a.session.streams))
	if err != nil {
		return r, err
	}
	if r.chosen, err = a.selectionOf(cmd, file); err != nil {
		return r, err
	}
	client, settings, err := a.session.platformFrom(cmd, a.info, file)
	if err != nil {
		return r, err
	}
	r.client, r.variableErr = client, settings.AccountErr
	if settings.Env != settings.ProfileEnv {
		return r, clierr.Usagef("--env or WINK_ENV is %s but profile %q is for %s: leave it out, or choose another profile",
			settings.Env, r.chosen.name, settings.ProfileEnv)
	}
	return r, nil
}

func (a accountCommands) selectAccount(cmd *cobra.Command, args []string) error {
	r, err := a.prepare(cmd, args)
	if err != nil {
		return err
	}
	value, chosen, client := r.value, r.chosen, r.client
	choose := a.session.chooser(cmd)
	if value == "" && choose == nil {
		return clierr.Usagef("say which account: wink account select <id, uniqueId or name>")
	}
	ctx := cmd.Context()
	id, err := identify(ctx, client, value, choose)
	if err != nil {
		return err
	}
	found, err := confirm(ctx, client, id)
	if err != nil {
		return err
	}
	// An interrupt that came with the answer still stops the change.
	if err := ctx.Err(); err != nil {
		return err
	}
	// Shown only once it is stored, but made before: a bad --jq or --columns must change nothing.
	shown, err := a.show(cmd, selectedAccount{found, chosen.name})
	if err != nil {
		return err
	}
	if err := a.store(ctx, chosen, found.ID); err != nil {
		return err
	}
	warnOfVariable(cmd, a.session.streams.Getenv("WINK_ACCOUNT"), r.variableErr)
	_, err = cmd.OutOrStdout().Write(shown)
	return err
}

// warnOfVariable says what WINK_ACCOUNT will do to the commands that follow a "select".
func warnOfVariable(cmd *cobra.Command, value string, unusable error) {
	switch {
	case value == "":
	case strings.TrimSpace(value) == "":
		say(cmd, "Warning: WINK_ACCOUNT is blank, so commands that read it will fail: unset it.")
	case unusable != nil:
		say(cmd, "Warning: %v, so commands that read it will fail: unset it.", unusable)
	default:
		say(cmd, "Warning: WINK_ACCOUNT is set, which takes precedence over the selected account.")
	}
}

// confirm asks the platform, which has the last word on whether this account may be used. The
// account returned has the id as the platform writes it, which is what gets stored.
func confirm(ctx context.Context, client account.Doer, id string) (account.Account, error) {
	found, _, err := account.Get(ctx, client, id)
	if err != nil {
		return account.Account{}, err
	}
	if !account.IsID(found.ID) || !strings.EqualFold(found.ID, id) {
		return account.Account{}, &clierr.Error{Code: clierr.General, Title: "Unexpected response",
			Detail: "the platform did not answer about the account that was asked for, so nothing was stored"}
	}
	return found, nil
}

// identify turns what was given, or else the person's choice among all accounts, into an id.
func identify(ctx context.Context, client account.Doer, value string, choose account.Chooser) (string, error) {
	if value != "" {
		return account.Resolve(ctx, client, value, choose)
	}
	accounts, err := account.List(ctx, client, "")
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(accounts, func(a account.Account) bool { return account.IsID(a.ID) }) {
		return "", &clierr.Error{Code: clierr.NotFound, Title: "Account not found", Detail: "you have no account to select"}
	}
	chosen, err := choose(ctx, accounts)
	return chosen.ID, err
}

// sameProfile reports whether now is still the profile the account was checked for.
func sameProfile(before, now config.Profile) bool {
	return (before.ID == "" || now.ID == before.ID) && environmentOf(now) == environmentOf(before) &&
		now.APIHost == before.APIHost && now.IntegrationsHost == before.IntegrationsHost && now.IAMHost == before.IAMHost
}

func (a accountCommands) store(ctx context.Context, chosen selection, id string) error {
	err := config.Update(configPath(a.session.streams), func(f config.File) (config.File, error) {
		// Waiting for another wink to finish writing takes time, and an interrupt may come then.
		if err := ctx.Err(); err != nil {
			return f, err
		}
		p, ok := f.Get(chosen.name)
		if !ok || !sameProfile(chosen.before, p) {
			return f, &clierr.Error{Code: clierr.General, Title: "Not selected", Detail: fmt.Sprintf(
				"profile %q was changed meanwhile, so nothing was stored: run the command again", chosen.name)}
		}
		changed, err := p.With("account", id)
		if err != nil {
			return f, err
		}
		// Writing the same settings again would only cost the comments in the file.
		if changed == p {
			return f, errUnchanged
		}
		return f.WithProfile(chosen.name, changed), nil
	})
	if errors.Is(err, errUnchanged) {
		return nil
	}
	return err
}

// show renders the result of "select" as the flags ask, without writing it yet.
func (a accountCommands) show(cmd *cobra.Command, result selectedAccount) ([]byte, error) {
	var shown bytes.Buffer
	streams := a.session.streams
	streams.Out = &shown
	err := output.Render(streams, a.session.options(cmd), output.Result{
		Data: result,
		Line: fmt.Sprintf("Selected %s (%s) in profile %s.", result.Name, result.ID, result.Profile),
	})
	return shown.Bytes(), err
}
