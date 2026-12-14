package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
)

// errUnchanged tells Update that there is nothing to write.
var errUnchanged = errors.New("nothing to change")

// environmentKeys are the settings that belong to one environment.
var environmentKeys = []string{"account", "api_host", "integrations_host", "iam_host"}

// newConfigCommand returns "wink config".
func newConfigCommand(s *session) *cobra.Command {
	group := &cobra.Command{Use: "config", Short: "Manage profiles and settings"}
	set := configCommand("set <key> <value>", "Change a setting of the profile", cobra.ExactArgs(2), s.set)
	set.ValidArgsFunction = completeSetting(true)
	get := configCommand("get <key>", "Show a stored setting of the profile", cobra.ExactArgs(1), s.get)
	get.ValidArgsFunction = completeSetting(false)
	unset := configCommand("unset <key>", "Remove a setting from the profile", cobra.ExactArgs(1), s.unset)
	unset.ValidArgsFunction = completeSetting(false)
	group.AddCommand(
		newConfigurationsCommand(s), set, get, unset,
		configCommand("list", "Show the stored settings of the profile", cobra.NoArgs, s.list),
	)
	return group
}

// configCommand returns a command that works on the config file itself, so that a selection that
// cannot be resolved does not stop it.
func configCommand(use, short string, args cobra.PositionalArgs, run func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: args, RunE: run,
		Annotations: map[string]string{settingsAnnotation: settingsFile},
	}
}

// say tells the person what changed. Standard output stays empty for scripts.
func say(cmd *cobra.Command, format string, a ...any) {
	// A message that cannot be written has nowhere else to go.
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), output.Sanitize(fmt.Sprintf(format, a...)))
}

// profileInputs are the inputs of set, get, unset and list, which act on a profile. --env and
// --account would suggest they changed what is read or written, so they are refused.
func (s *session) profileInputs(cmd *cobra.Command) (config.Inputs, error) {
	if err := refuseFlags(cmd, "env", "account"); err != nil {
		return config.Inputs{}, err
	}
	return inputs(cmd, s.streams.Getenv), nil
}

func (s *session) set(cmd *cobra.Command, args []string) error {
	if args[1] == "" {
		return clierr.Usagef("the value is empty: use \"wink config unset %s\"", args[0])
	}
	return s.change(cmd, args[0], args[1])
}

func (s *session) unset(cmd *cobra.Command, args []string) error {
	return s.change(cmd, args[0], "")
}

// change sets or, with an empty value, unsets one key of the selected profile.
func (s *session) change(cmd *cobra.Command, key, value string) error {
	in, err := s.profileInputs(cmd)
	if err != nil {
		return err
	}
	var name, oldEnv string
	var removed []string
	err = config.Update(configPath(s.streams), func(f config.File) (config.File, error) {
		selected, before, err := config.Selected(f, in)
		if err != nil {
			return f, err
		}
		after, err := before.With(key, value)
		if err != nil {
			return f, err
		}
		if err := checkEnvironment(key, before, s.streams.Getenv("WINK_ENV")); err != nil {
			return f, err
		}
		name, oldEnv = selected, environmentOf(before)
		// Writing the same settings again would only cost the comments in the file.
		if after == before {
			return f, errUnchanged
		}
		after, removed, err = leaveEnvironment(before, after)
		return f.WithProfile(selected, after), err
	})
	if errors.Is(err, errUnchanged) {
		say(cmd, "Nothing changed in profile %s.", name)
		return nil
	}
	if err != nil {
		return err
	}
	if value == "" {
		say(cmd, "Unset %s in profile %s.", key, name)
	} else {
		say(cmd, "Set %s in profile %s.", key, name)
	}
	if len(removed) > 0 {
		say(cmd, "Removed what belonged to %s: %s.", oldEnv, strings.Join(removed, ", "))
	}
	return nil
}

func environmentOf(p config.Profile) string {
	return cmp.Or(p.Env, config.DefaultEnv)
}

// checkEnvironment stops a value meant for the environment of WINK_ENV from being stored in a
// profile of another one.
func checkEnvironment(key string, p config.Profile, variable string) error {
	if variable == "" || !slices.Contains(environmentKeys, key) {
		return nil
	}
	if _, err := p.With("env", variable); err != nil {
		return clierr.Usagef("WINK_ENV: %s", err.Error())
	}
	if variable != environmentOf(p) {
		return clierr.Usagef("WINK_ENV is %s but this profile is for %s: unset WINK_ENV, or choose another profile", variable, environmentOf(p))
	}
	return nil
}

// leaveEnvironment drops the account and hosts of a profile that has moved to another environment,
// and describes what it dropped.
func leaveEnvironment(before, after config.Profile) (config.Profile, []string, error) {
	if environmentOf(before) == environmentOf(after) {
		return after, nil, nil
	}
	var removed []string
	for _, key := range environmentKeys {
		value, err := after.Value(key)
		if err != nil {
			return after, nil, err
		}
		if value == "" {
			continue
		}
		if after, err = after.With(key, ""); err != nil {
			return after, nil, err
		}
		removed = append(removed, key+" "+value)
	}
	return after, removed, nil
}

// selected reads the profile that get and list show.
func (s *session) selected(cmd *cobra.Command) (config.Profile, error) {
	in, err := s.profileInputs(cmd)
	if err != nil {
		return config.Profile{}, err
	}
	f, err := config.Load(configPath(s.streams))
	if err != nil {
		return config.Profile{}, err
	}
	_, p, err := config.Selected(f, in)
	return p, err
}

func (s *session) get(cmd *cobra.Command, args []string) error {
	p, err := s.selected(cmd)
	if err != nil {
		return err
	}
	value, err := p.Value(args[0])
	if err != nil {
		return err
	}
	return s.render(cmd, output.Result{Data: value})
}

func (s *session) list(cmd *cobra.Command, _ []string) error {
	p, err := s.selected(cmd)
	if err != nil {
		return err
	}
	stored := map[string]string{}
	for _, key := range config.Keys() {
		value, err := p.Value(key)
		if err != nil {
			return err
		}
		if value != "" {
			stored[key] = value
		}
	}
	return s.render(cmd, output.Result{Data: stored})
}
