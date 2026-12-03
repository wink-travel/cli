package cmd

import (
	"context"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

// The environment variables that give wink a credential without a login.
const (
	envToken        = "WINK_TOKEN"
	envClientID     = "WINK_CLIENT_ID"
	envClientSecret = "WINK_CLIENT_SECRET" //nolint:gosec // a variable name, not a secret
)

// Where the credential of a run comes from. The first of these that is set is used: WINK_TOKEN, then a
// machine client from the environment, then the stored login of the profile.
const (
	sourceToken   = envToken
	sourceClient  = envClientID
	sourceProfile = "profile"
)

// value is an environment variable without the white space that a file or a secret store may add.
func value(getenv func(string) string, name string) string { return strings.TrimSpace(getenv(name)) }

// envAllowCustomHosts says that a credential of the environment may go to hosts that are not Wink's own.
const envAllowCustomHosts = "WINK_ALLOW_CUSTOM_HOSTS"

// checkEnvHosts refuses to send a credential of the environment to hosts that are not those of an
// environment of Wink's. Unlike a stored login, which belongs to the hosts it was made against, it would
// go wherever a stray WINK_*_HOST variable points.
func checkEnvHosts(hosts config.Hosts, getenv func(string) string) error {
	if allowed := strings.ToLower(value(getenv, envAllowCustomHosts)); allowed == "1" || allowed == "true" {
		return nil
	}
	for _, env := range environments {
		if hosts == config.Preset(env) {
			return nil
		}
	}
	return clierr.Usagef("%s would be sent to hosts that are not Wink's own (%s): set %s=true if that is meant",
		envCredentialLabel(getenv), hosts.IAM, envAllowCustomHosts)
}

// envCredentialLabel names the credential of the environment for a message.
func envCredentialLabel(getenv func(string) string) string {
	if envCredentialName(getenv) == sourceToken {
		return envToken
	}
	return envClientID + " and " + envClientSecret
}

// credentialTokens is a token source that can also give a token that is certain not to have ended.
type credentialTokens interface {
	api.TokenSource
	Unexpired(ctx context.Context) (string, error)
}

// envCredential is a credential given by the environment.
type envCredential struct {
	// name is where it comes from: sourceToken or sourceClient.
	name   string
	tokens credentialTokens
	// machine is set for a machine client, which knows the login it minted.
	machine *auth.MachineSource
}

// envCredentialName says which credential the environment gives, without looking into it: "" for none.
func envCredentialName(getenv func(string) string) string {
	switch {
	case value(getenv, envToken) != "":
		return sourceToken
	case value(getenv, envClientID) != "" || value(getenv, envClientSecret) != "":
		return sourceClient
	}
	return ""
}

// envCredential returns the credential the environment gives, or false when it gives none. A machine
// client given by one variable alone is refused rather than skipped: a run that was meant to use it must
// not go on with some other login.
func (s *session) envCredential(store *credential.Store, options api.Options) (envCredential, bool, error) {
	getenv := s.streams.Getenv
	name := envCredentialName(getenv)
	if name == "" {
		return envCredential{}, false, nil
	}
	if err := checkEnvHosts(options.Hosts, getenv); err != nil {
		return envCredential{}, false, err
	}
	switch name {
	case sourceToken:
		token := value(getenv, envToken)
		if strings.ContainsFunc(token, unicode.IsSpace) || strings.ContainsFunc(token, unicode.IsControl) {
			return envCredential{}, false, clierr.Usagef("%s is not a bearer token: it holds white space or control characters", envToken)
		}
		return envCredential{name: sourceToken, tokens: auth.NewStaticSource(token)}, true, nil
	case sourceClient:
		id, secret := value(getenv, envClientID), value(getenv, envClientSecret)
		if id == "" || secret == "" {
			return envCredential{}, false, clierr.Usagef("%s and %s must be set together", envClientID, envClientSecret)
		}
		// The cache holds a token, never the secret, and a keychain that is missing is not worth a warning
		// at every start of a pipeline.
		machine := auth.NewMachineSource(auth.MachineOptions{
			ClientID: id, Secret: credential.Secret(secret), Store: store.Quiet(), API: options,
		})
		return envCredential{name: sourceClient, tokens: machine, machine: machine}, true, nil
	}
	return envCredential{}, false, nil
}

// profileTokens is the source of the stored login of the profile of this run. A failure to have a login
// says which profile to log in, as "wink auth token" does.
func (s *session) profileTokens(cmd *cobra.Command, store *credential.Store, settings config.Settings, options api.Options) credentialTokens {
	source := auth.NewSource(auth.SourceOptions{
		Store: store, ProfileID: settings.LoginID, API: options,
		Warn: func(warning string) { say(cmd, "Warning: %s", warning) },
	})
	return advisedSource{TokenSource: source, advice: s.adviceFor(cmd, store, settings), unexpired: source.Unexpired}
}

// tokens returns where the token of this run comes from, and the name of that: WINK_TOKEN, then a
// machine client of the environment, then the stored login of the profile.
func (s *session) tokens(cmd *cobra.Command, store *credential.Store, settings config.Settings, options api.Options) (credentialTokens, string, error) {
	env, ok, err := s.envCredential(store, options)
	switch {
	case err != nil:
		return nil, "", err
	case ok:
		return env.tokens, env.name, nil
	}
	return s.profileTokens(cmd, store, settings, options), sourceProfile, nil
}
