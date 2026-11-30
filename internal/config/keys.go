// Package config reads, writes and resolves the settings of the wink command line. It never holds
// secrets.
package config

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
)

// Profile is one named configuration. An empty field is unset.
type Profile struct {
	// ID tells this profile apart from any other of the same name, so that a stored login is never
	// picked up by a later one.
	ID               string `yaml:"id,omitempty"`
	Env              string `yaml:"env,omitempty"`
	Account          string `yaml:"account,omitempty"`
	Output           string `yaml:"output,omitempty"`
	APIHost          string `yaml:"api_host,omitempty"`
	IntegrationsHost string `yaml:"integrations_host,omitempty"`
	IAMHost          string `yaml:"iam_host,omitempty"`
}

type key struct {
	name string
	// field points at the value of this key in p.
	field func(p *Profile) *string
	// check returns the stored form of a value.
	check func(value string) (string, error)
}

var keys = []key{
	{"env", func(p *Profile) *string { return &p.Env }, oneOf("environment", envs)},
	{"account", func(p *Profile) *string { return &p.Account }, checkAccount},
	{"output", func(p *Profile) *string { return &p.Output }, oneOf("output format", output.Formats())},
	{"api_host", func(p *Profile) *string { return &p.APIHost }, CanonicalHost},
	{"integrations_host", func(p *Profile) *string { return &p.IntegrationsHost }, CanonicalHost},
	{"iam_host", func(p *Profile) *string { return &p.IAMHost }, CanonicalHost},
}

// Keys lists the settings a profile can hold.
func Keys() []string {
	names := make([]string, len(keys))
	for i, k := range keys {
		names[i] = k.name
	}
	return names
}

func findKey(name string) (key, error) {
	i := slices.IndexFunc(keys, func(k key) bool { return k.name == name })
	if i < 0 {
		return key{}, clierr.Usagef("unknown key %q: use one of %s", name, strings.Join(Keys(), ", "))
	}
	return keys[i], nil
}

// Value returns the stored value of a key, or "" when it is unset.
func (p Profile) Value(name string) (string, error) {
	k, err := findKey(name)
	if err != nil {
		return "", err
	}
	return *k.field(&p), nil
}

// With returns p with one key set to a checked value. An empty value unsets it.
func (p Profile) With(name, value string) (Profile, error) {
	k, err := findKey(name)
	if err != nil {
		return Profile{}, err
	}
	if value != "" {
		if value, err = k.check(value); err != nil {
			return Profile{}, err
		}
	}
	// p is a copy, so the caller's profile stays as it was.
	*k.field(&p) = value
	return p, nil
}

func oneOf(what string, valid []string) func(string) (string, error) {
	return func(value string) (string, error) {
		if !slices.Contains(valid, value) {
			return "", clierr.Usagef("unknown %s %q: use one of %s", what, value, strings.Join(valid, ", "))
		}
		return value, nil
	}
}

func checkAccount(value string) (string, error) {
	if value == "" || !utf8.ValidString(value) || output.Sanitize(value) != value || strings.ContainsFunc(value, unicode.IsSpace) {
		return "", clierr.Usagef("invalid account %q: it cannot hold spaces or control characters", value)
	}
	return value, nil
}

// overrideAccount returns p with the account of one run, which unlike a stored one may be a name,
// spaces and all.
func overrideAccount(p Profile, value string) (Profile, error) {
	if strings.TrimSpace(value) == "" {
		return Profile{}, clierr.Usagef("the account is blank")
	}
	if !utf8.ValidString(value) || output.Sanitize(value) != value {
		return Profile{}, clierr.Usagef("invalid account %q: it cannot hold control characters", value)
	}
	// p is a copy, so the caller's profile stays as it was.
	p.Account = value
	return p, nil
}

var profileName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

// ValidateName checks the name of a profile.
func ValidateName(name string) error {
	if !profileName.MatchString(name) {
		return clierr.Usagef("invalid profile name %q: use a lowercase letter, then up to 62 lowercase letters, digits or hyphens", name)
	}
	return nil
}
