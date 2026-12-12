package config

import (
	"cmp"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// Inputs are what one invocation says about settings. An empty flag value means it was not given.
type Inputs struct {
	Profile, Env, Account string
	Getenv                func(string) string
	// OutputChosen says that a flag already chooses the shape of the output, so WINK_OUTPUT is not
	// read.
	OutputChosen bool
}

// withAccount applies the account of the run. An unusable WINK_ACCOUNT does not fail here, because
// not every command uses the account: p is returned without one, with the error for those that do.
func (in Inputs) withAccount(p Profile) (changed Profile, deferred, err error) {
	v := in.given("--account", in.Account, "WINK_ACCOUNT")
	changed, err = override(p, "account", v)
	if err == nil || v.source != "WINK_ACCOUNT" {
		return changed, nil, err
	}
	// The account of the profile must not stand in for the one that was asked for.
	p.Account = ""
	return p, err, nil
}

func (in Inputs) outputVariable() value {
	if in.OutputChosen {
		return value{}
	}
	return in.given("", "", "WINK_OUTPUT")
}

// Settings are the resolved settings of one invocation.
type Settings struct {
	Profile, Env, Account string
	// AccountErr says why WINK_ACCOUNT cannot be used, and then Account is "". A command that uses
	// the account returns it.
	AccountErr error
	// ProfileEnv is the environment of the profile itself, which Env may not be. The profile's
	// account, hosts and login are used only when the two are the same.
	ProfileEnv string
	// Output is the configured output format, or "" when there is none.
	Output string
	// Hosts are canonical, so they compare exactly.
	Hosts Hosts
	// LoginID is the profile whose stored login may be used, or "" for none. A stored login also
	// records the three Hosts it was made against, and must be used only when all three equal
	// these; otherwise the user is not logged in. This holds however a host changed.
	LoginID string
}

// value is a setting together with where it came from, for error messages.
type value struct{ source, text string }

// given returns the flag value, else the environment variable.
func (in Inputs) given(flagName, flagValue, variable string) value {
	if flagValue != "" {
		return value{flagName, flagValue}
	}
	return value{variable, in.Getenv(variable)}
}

// override returns p with the key set to v, when v holds anything.
func override(p Profile, key string, v value) (Profile, error) {
	if v.text == "" {
		return p, nil
	}
	var changed Profile
	var err error
	if key == "account" {
		changed, err = overrideAccount(p, v.text)
	} else {
		changed, err = p.With(key, v.text)
	}
	if err != nil {
		return Profile{}, clierr.Usagef("%s: %s", v.source, err.Error())
	}
	return changed, nil
}

// Selected returns the profile chosen by --profile, WINK_PROFILE or the active profile.
func Selected(f File, in Inputs) (string, Profile, error) {
	chosen := in.given("--profile", in.Profile, "WINK_PROFILE")
	name := cmp.Or(chosen.text, f.ActiveName())
	p, ok := f.Get(name)
	if !ok {
		source := chosen.source
		if chosen.text == "" {
			source = "active_profile"
		}
		return "", Profile{}, clierr.Usagef("%s: there is no profile %q: use one of %s",
			source, name, strings.Join(f.Names(), ", "))
	}
	return name, p, nil
}

// Resolve takes each setting from the flag, the environment variable, the profile and the preset, in
// that order. In another environment than the profile's own, the profile's account, hosts and login
// are left out.
func Resolve(f File, in Inputs) (Settings, error) {
	name, stored, err := Selected(f, in)
	if err != nil {
		return Settings{}, err
	}
	profileEnv := cmp.Or(stored.Env, DefaultEnv)
	p, err := override(stored, "env", in.given("--env", in.Env, "WINK_ENV"))
	if err != nil {
		return Settings{}, err
	}
	env := cmp.Or(p.Env, DefaultEnv)
	if env != profileEnv {
		p = Profile{Output: p.Output}
	}
	p, accountErr, err := in.withAccount(p)
	if err != nil {
		return Settings{}, err
	}
	overrides := []struct {
		key string
		v   value
	}{
		{"output", in.outputVariable()},
		{"api_host", in.given("", "", "WINK_API_HOST")},
		{"integrations_host", in.given("", "", "WINK_INTEGRATIONS_HOST")},
		{"iam_host", in.given("", "", "WINK_IAM_HOST")},
	}
	for _, o := range overrides {
		if p, err = override(p, o.key, o.v); err != nil {
			return Settings{}, err
		}
	}
	preset := Preset(env)
	return Settings{
		Profile:    name,
		Env:        env,
		ProfileEnv: profileEnv,
		Account:    p.Account,
		AccountErr: accountErr,
		Output:     p.Output,
		Hosts: Hosts{
			API:          cmp.Or(p.APIHost, preset.API),
			Integrations: cmp.Or(p.IntegrationsHost, preset.Integrations),
			IAM:          cmp.Or(p.IAMHost, preset.IAM),
		},
		LoginID: p.ID,
	}, nil
}

// ConfiguredOutput returns WINK_OUTPUT, else the output format of the selected profile. It does not
// need the rest of the settings to be valid, nor the profile to exist.
func ConfiguredOutput(f File, in Inputs) (string, error) {
	p, err := override(Profile{}, "output", in.outputVariable())
	if err != nil || p.Output != "" {
		return p.Output, err
	}
	if _, selected, err := Selected(f, in); err == nil {
		return selected.Output, nil
	}
	return "", nil
}
