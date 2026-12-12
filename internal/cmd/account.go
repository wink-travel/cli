package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// Where the account of a run comes from.
const (
	fromFlag     = "flag"
	fromVariable = "environment"
	fromProfile  = "profile"
)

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
		// It finds the account to put in the variable, so the variable must not stop it (#97).
		Annotations: map[string]string{accountAnnotation: accountNeverRead},
		RunE:        func(cmd *cobra.Command, _ []string) error { return a.list(cmd, accountType) },
	}
	list.Flags().StringVar(&accountType, "type", "", "only accounts of this type, such as HOTEL or TRAVEL_AGENT")
	group.AddCommand(
		list,
		&cobra.Command{Use: "select [<account>]", Short: "Select the account the profile acts on", Args: cobra.MaximumNArgs(1), RunE: a.selectAccount,
			Annotations: map[string]string{accountAnnotation: accountNeverRead}},
		&cobra.Command{Use: "current", Short: "Show the selected account", Args: cobra.NoArgs, RunE: a.current},
		&cobra.Command{Use: "get [<account>]", Short: "Show everything about an account", Args: cobra.MaximumNArgs(1), RunE: a.get,
			Annotations: map[string]string{accountAnnotation: accountFromArgument}},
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
		return "", clierr.Usagef("%s", s.noAccount(cmd, settings))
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

func (s *session) accountSource(cmd *cobra.Command) string {
	switch {
	case cmd.Flags().Changed("account"):
		return fromFlag
	case s.streams.Getenv("WINK_ACCOUNT") != "":
		return fromVariable
	}
	return fromProfile
}

// selectHint is the command that selects an account in the profile of this run. A profile named by
// flag has to be named again, and a WINK_ENV for another environment overridden again; what the
// variables say otherwise stays in force by itself.
func (s *session) selectHint(cmd *cobra.Command, settings config.Settings) string {
	command := "wink account select"
	if profile, _ := cmd.Flags().GetString("profile"); profile != "" {
		command += " --profile " + profile
	}
	if env := s.streams.Getenv("WINK_ENV"); env != "" && env != settings.ProfileEnv {
		command += " --env " + settings.ProfileEnv
	}
	return `"` + command + `"`
}

// noAccount says why a run has no account, and what would give it one. In another environment than
// the profile's, neither selecting one nor naming one would do: its login is not used there either.
func (s *session) noAccount(cmd *cobra.Command, settings config.Settings) string {
	if settings.Env != settings.ProfileEnv {
		return fmt.Sprintf("no account is selected for %s, because profile %q is for %s: use a profile for %s",
			settings.Env, settings.Profile, settings.ProfileEnv, settings.Env)
	}
	return "no account is selected: run " + s.selectHint(cmd, settings) + ", or pass --account"
}

func (a accountCommands) current(cmd *cobra.Command, _ []string) error {
	client, settings, err := a.session.platform(cmd, a.info)
	if err != nil {
		return err
	}
	// Asked what is selected, "nothing" is an answer not found rather than a mistake in the call.
	if settings.Account == "" {
		return &clierr.Error{Code: clierr.NotFound, Title: "No account selected", Detail: a.session.noAccount(cmd, settings)}
	}
	id, err := a.session.accountID(cmd, client, settings)
	if err != nil {
		return err
	}
	found, _, err := account.Get(cmd.Context(), client, id)
	if err != nil {
		return a.suggestAnother(cmd, settings, err)
	}
	return a.session.render(cmd, output.Result{Data: currentAccount{found, a.session.accountSource(cmd)}})
}

// suggestAnother adds to a refusal of the account what to do about it, which depends on where the
// account came from.
func (a accountCommands) suggestAnother(cmd *cobra.Command, settings config.Settings, err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Status != http.StatusForbidden {
		return err
	}
	refused := *typed
	advice := "choose another account with " + a.session.selectHint(cmd, settings)
	switch a.session.accountSource(cmd) {
	case fromFlag:
		advice = "give another account with --account"
	case fromVariable:
		advice = "change or unset WINK_ACCOUNT"
	}
	refused.Detail = typed.Error() + ": " + advice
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
