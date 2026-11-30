package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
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

// selectionOf reads the profile the choice is for.
func (a accountCommands) selectionOf(cmd *cobra.Command) (selection, error) {
	file, err := config.Load(configPath(a.session.streams))
	if err != nil {
		return selection{}, err
	}
	name, before, err := config.Selected(file, inputs(cmd, a.session.streams.Getenv))
	return selection{name, before}, err
}

func (a accountCommands) selectAccount(cmd *cobra.Command, args []string) error {
	if err := refuseFlags(cmd, "account"); err != nil {
		return err
	}
	var value string
	if len(args) == 1 {
		var err error
		if value, err = named(cmd, args[0]); err != nil {
			return err
		}
	}
	chosen, err := a.selectionOf(cmd)
	if err != nil {
		return err
	}
	client, settings, err := a.session.platform(cmd, a.info)
	if err != nil {
		return err
	}
	if own := environmentOf(chosen.before); settings.Env != own {
		return clierr.Usagef("--env or WINK_ENV is %s but profile %q is for %s: leave it out, or choose another profile",
			settings.Env, chosen.name, own)
	}
	choose := a.session.chooser(cmd)
	if value == "" && choose == nil {
		return clierr.Usagef("say which account: wink account select <id, uniqueId or name>")
	}
	ctx := cmd.Context()
	id, err := identify(ctx, client, value, choose)
	if err != nil {
		return err
	}
	// The platform has the last word on whether this account may be used.
	found, _, err := account.Get(ctx, client, id)
	if err != nil {
		return err
	}
	// An interrupt that came with the answer still stops the change.
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := a.store(chosen, id); err != nil {
		return err
	}
	return a.selected(cmd, selectedAccount{found, chosen.name})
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

func (a accountCommands) store(chosen selection, id string) error {
	err := config.Update(configPath(a.session.streams), func(f config.File) (config.File, error) {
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

func (a accountCommands) selected(cmd *cobra.Command, result selectedAccount) error {
	if strings.TrimSpace(a.session.streams.Getenv("WINK_ACCOUNT")) != "" {
		say(cmd, "Warning: WINK_ACCOUNT is set, which takes precedence over the selected account.")
	}
	return a.session.render(cmd, output.Result{
		Data: result,
		Line: fmt.Sprintf("Selected %s (%s) in profile %s.", result.Name, result.ID, result.Profile),
	})
}
