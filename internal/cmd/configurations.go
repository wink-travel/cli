package cmd

import (
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
)

// newConfigurationsCommand returns "wink config configurations".
func newConfigurationsCommand(s *session) *cobra.Command {
	group := &cobra.Command{Use: "configurations", Short: "Manage named profiles"}
	activate := configCommand("activate <name>", "Make a profile the one used by default", cobra.ExactArgs(1), s.activate)
	describe := configCommand("describe <name>", "Show the settings and hosts of a profile", cobra.ExactArgs(1), s.describe)
	remove := configCommand("delete <name>", "Delete a profile", cobra.ExactArgs(1), s.deleteProfile)
	for _, command := range []*cobra.Command{activate, describe, remove} {
		command.ValidArgsFunction = completeProfileArgument(s)
	}
	group.AddCommand(
		configCommand("create <name>", "Create a profile, optionally with --env and --account", cobra.ExactArgs(1), s.create),
		configCommand("list", "List the profiles", cobra.NoArgs, s.listProfiles),
		activate, describe, remove,
	)
	return group
}

// existing returns the profile of that name.
func existing(f config.File, name string) (config.Profile, error) {
	p, ok := f.Get(name)
	if !ok {
		return config.Profile{}, clierr.Usagef("there is no profile %q: use one of %s", name, strings.Join(f.Names(), ", "))
	}
	return p, nil
}

func (s *session) create(cmd *cobra.Command, args []string) error {
	name, in := args[0], inputs(cmd, s.streams.Getenv)
	if err := config.ValidateName(name); err != nil {
		return err
	}
	p, err := config.Profile{}.With("env", in.Env)
	if err != nil {
		return err
	}
	if p, err = p.With("account", in.Account); err != nil {
		return err
	}
	// Without --env, nothing says which environment an account given here belongs to but WINK_ENV.
	if in.Account != "" && in.Env == "" {
		if err := checkNewEnvironment(s.streams.Getenv("WINK_ENV")); err != nil {
			return err
		}
	}
	var active bool
	err = config.Update(configPath(s.streams), func(f config.File) (config.File, error) {
		active = name == f.ActiveName()
		if _, taken := f.Get(name); taken {
			return f, clierr.Usagef("profile %q already exists", name)
		}
		return f.WithProfile(name, p), nil
	})
	if err != nil {
		return err
	}
	if active {
		say(cmd, "Created profile %s. It is now the active one: active_profile already named it.", name)
		s.warnIfOverridden(cmd, name)
		return nil
	}
	say(cmd, "Created profile %s. To use it: wink config configurations activate %s", name, name)
	return nil
}

// checkNewEnvironment stops an account meant for the environment of WINK_ENV from being stored in a
// new profile, which is for the default one.
func checkNewEnvironment(variable string) error {
	if variable == "" || variable == config.DefaultEnv {
		return nil
	}
	if _, err := (config.Profile{}).With("env", variable); err != nil {
		return clierr.Usagef("WINK_ENV: %s", err.Error())
	}
	return clierr.Usagef("WINK_ENV is %s but the new profile would be for %s: pass --env %s, or unset WINK_ENV",
		variable, config.DefaultEnv, variable)
}

func (s *session) activate(cmd *cobra.Command, args []string) error {
	if err := refuseFlags(cmd, "env", "account"); err != nil {
		return err
	}
	name := args[0]
	err := config.Update(configPath(s.streams), func(f config.File) (config.File, error) {
		if _, err := existing(f, name); err != nil {
			return f, err
		}
		if name == f.ActiveName() {
			return f, errUnchanged
		}
		return f.WithActive(name), nil
	})
	if err != nil && !errors.Is(err, errUnchanged) {
		return err
	}
	say(cmd, "Activated profile %s.", name)
	s.warnIfOverridden(cmd, name)
	return nil
}

// warnIfOverridden says when WINK_PROFILE keeps the active profile name from being the one used.
func (s *session) warnIfOverridden(cmd *cobra.Command, name string) {
	if chosen := s.streams.Getenv("WINK_PROFILE"); chosen != "" && chosen != name {
		say(cmd, "Warning: WINK_PROFILE is %q, which takes precedence over the active profile.", chosen)
	}
}

type profileSummary struct {
	Name    string `json:"name"`
	Active  bool   `json:"active"`
	Env     string `json:"env"`
	Account string `json:"account"`
}

func (s *session) listProfiles(cmd *cobra.Command, _ []string) error {
	if err := refuseFlags(cmd, "env", "account"); err != nil {
		return err
	}
	f, err := config.Load(configPath(s.streams))
	if err != nil {
		return err
	}
	names := f.Names()
	rows := make([]profileSummary, len(names))
	for i, name := range names {
		p, err := existing(f, name)
		if err != nil {
			return err
		}
		rows[i] = profileSummary{Name: name, Active: name == f.ActiveName(), Env: environmentOf(p), Account: p.Account}
	}
	return s.render(cmd, output.Result{Data: rows})
}

type profileDetail struct {
	Name             string       `json:"name"`
	Active           bool         `json:"active"`
	Env              string       `json:"env,omitempty"`
	Account          string       `json:"account,omitempty"`
	Output           string       `json:"output,omitempty"`
	APIHost          string       `json:"api_host,omitempty"`
	IntegrationsHost string       `json:"integrations_host,omitempty"`
	IAMHost          string       `json:"iam_host,omitempty"`
	Hosts            config.Hosts `json:"hosts"`
}

func (s *session) describe(cmd *cobra.Command, args []string) error {
	if err := refuseFlags(cmd, "env", "account"); err != nil {
		return err
	}
	name := args[0]
	f, err := config.Load(configPath(s.streams))
	if err != nil {
		return err
	}
	p, err := existing(f, name)
	if err != nil {
		return err
	}
	// The hosts this profile leads to by itself, whatever the flags and variables say.
	alone, err := config.Resolve(f, config.Inputs{Profile: name, Getenv: func(string) string { return "" }})
	if err != nil {
		return err
	}
	return s.render(cmd, output.Result{Data: profileDetail{
		Name: name, Active: name == f.ActiveName(), Env: p.Env, Account: p.Account, Output: p.Output,
		APIHost: p.APIHost, IntegrationsHost: p.IntegrationsHost, IAMHost: p.IAMHost, Hosts: alone.Hosts,
	}})
}

func (s *session) deleteProfile(cmd *cobra.Command, args []string) error {
	if err := refuseFlags(cmd, "env", "account"); err != nil {
		return err
	}
	name := args[0]
	// Made first, so that a mistake in the environment stops the command before anything is deleted.
	store, err := s.credentials(cmd)
	if err != nil {
		return err
	}
	var loginID string
	err = config.Update(configPath(s.streams), func(f config.File) (config.File, error) {
		p, err := existing(f, name)
		loginID = p.ID
		switch {
		case err != nil:
			return f, err
		case name == config.DefaultProfile:
			return f, clierr.Usagef("the %s profile cannot be deleted", name)
		case name == f.ActiveName():
			return f, clierr.Usagef("profile %q is active: activate another one first", name)
		}
		return f.Without(name), nil
	})
	if err != nil {
		return err
	}
	say(cmd, "Deleted profile %s.", name)
	deleteLogin(cmd, store, loginID)
	forgetAccounts(s.streams, name)
	return nil
}
