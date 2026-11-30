package cmd

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

const selectHint = `"wink account select"`

// accountCommands are "wink account" and what they share.
type accountCommands struct {
	session *session
	info    version.Info
}

// newAccountCommand returns "wink account".
func newAccountCommand(info version.Info, s *session) *cobra.Command {
	a := accountCommands{session: s, info: info}
	group := &cobra.Command{Use: "account", Short: "Choose the account (managing entity) to act on"}
	var accountType string
	list := &cobra.Command{
		Use: "list", Short: "List your accounts", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return a.list(cmd, accountType) },
	}
	list.Flags().StringVar(&accountType, "type", "", "only accounts of this type, such as HOTEL or TRAVEL_AGENT")
	group.AddCommand(
		list,
		&cobra.Command{Use: "select [<account>]", Short: "Select the account the profile acts on", Args: cobra.MaximumNArgs(1), RunE: a.selectAccount},
		&cobra.Command{Use: "current", Short: "Show the selected account", Args: cobra.NoArgs, RunE: a.current},
		&cobra.Command{Use: "get [<account>]", Short: "Show everything about an account", Args: cobra.MaximumNArgs(1), RunE: a.get},
	)
	return group
}

// chooser asks the person which account is meant, or is nil when there is nobody to ask.
func (s *session) chooser(cmd *cobra.Command) account.Chooser {
	if s.streams.In == nil || !s.streams.InTTY || !s.streams.ErrTTY {
		return nil
	}
	return func(ctx context.Context, accounts []account.Account) (account.Account, error) {
		say(cmd, "Which account?")
		return account.Pick(ctx, s.streams.In, cmd.ErrOrStderr(), accounts)
	}
}

// accountID is the id of the account a command acts on: that of --account, WINK_ACCOUNT or the
// profile, looked up when it is a name. Account-scoped commands call this and do not read the
// setting themselves.
func (s *session) accountID(cmd *cobra.Command, client account.Doer, settings config.Settings) (string, error) {
	if settings.Account == "" {
		return "", clierr.Usagef("no account is selected: run %s, or pass --account", selectHint)
	}
	return account.Resolve(cmd.Context(), client, settings.Account, s.chooser(cmd))
}

func (a accountCommands) list(cmd *cobra.Command, accountType string) error {
	// It would suggest that the list is narrowed to one account.
	if err := refuseFlags(cmd, "account"); err != nil {
		return err
	}
	if cmd.Flags().Changed("type") && strings.TrimSpace(accountType) == "" {
		return clierr.Usagef("--type is empty: give it a value, or leave it out")
	}
	client, _, err := a.session.platform(cmd, a.info)
	if err != nil {
		return err
	}
	accounts, err := account.List(cmd.Context(), client, strings.ToUpper(accountType))
	if err != nil {
		return err
	}
	return a.session.render(cmd, output.Result{Data: accounts})
}

// currentAccount is the selected account and what selected it.
type currentAccount struct {
	account.Account
	Source string `json:"source"`
}

func (a accountCommands) source(cmd *cobra.Command) string {
	switch {
	case cmd.Flags().Changed("account"):
		return "flag"
	case a.session.streams.Getenv("WINK_ACCOUNT") != "":
		return "environment"
	}
	return "profile"
}

func (a accountCommands) current(cmd *cobra.Command, _ []string) error {
	client, settings, err := a.session.platform(cmd, a.info)
	if err != nil {
		return err
	}
	// Asked what is selected, "nothing" is an answer not found rather than a mistake in the call.
	if settings.Account == "" {
		return &clierr.Error{Code: clierr.NotFound, Title: "No account selected",
			Detail: "no account is selected: run " + selectHint}
	}
	id, err := a.session.accountID(cmd, client, settings)
	if err != nil {
		return err
	}
	found, _, err := account.Get(cmd.Context(), client, id)
	if err != nil {
		return suggestAnother(err)
	}
	return a.session.render(cmd, output.Result{Data: currentAccount{found, a.source(cmd)}})
}

// suggestAnother adds to a refusal of the selected account what to do about it.
func suggestAnother(err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Status != http.StatusForbidden {
		return err
	}
	refused := *typed
	refused.Detail = typed.Error() + ": choose another account with " + selectHint
	return &refused
}

// named takes the account an argument gives, which beats the variable and the profile.
func named(cmd *cobra.Command, value string) (string, error) {
	if cmd.Flags().Changed("account") {
		return "", clierr.Usagef("give the account as an argument or with --account, not both")
	}
	if strings.TrimSpace(value) == "" {
		return "", clierr.Usagef("the account is empty: give it a value, or leave it out")
	}
	return value, nil
}

func (a accountCommands) get(cmd *cobra.Command, args []string) error {
	var given string
	if len(args) == 1 {
		var err error
		if given, err = named(cmd, args[0]); err != nil {
			return err
		}
	}
	client, settings, err := a.session.platform(cmd, a.info)
	if err != nil {
		return err
	}
	if given != "" {
		settings.Account = given
	}
	id, err := a.session.accountID(cmd, client, settings)
	if err != nil {
		return err
	}
	_, raw, err := account.Get(cmd.Context(), client, id)
	if err != nil {
		return err
	}
	return a.session.render(cmd, output.Result{Data: raw})
}
