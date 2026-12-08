package cmd

import (
	"context"
	"io"
	"strings"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

// maxSecret is more than any client secret takes.
const maxSecret = 64 << 10

// readClient settles who a machine client is before anything is sent. The secret comes from standard
// input or the environment, never from a flag.
func (l *loginRun) readClient() error {
	if !l.options.clientCredentials {
		for _, name := range []string{"client-id", "client-secret-stdin"} {
			if l.cmd.Flags().Changed(name) {
				return clierr.Usagef("--%s needs --client-credentials", name)
			}
		}
		return nil
	}
	// A machine client has the scopes of its application, and nobody to approve anything.
	if err := refuseFlags(l.cmd, "scopes", "no-browser"); err != nil {
		return err
	}
	getenv := l.session.streams.Getenv
	l.clientID = l.options.clientID
	if l.clientID == "" {
		l.clientID = value(getenv, envClientID)
	}
	if l.clientID == "" {
		return clierr.Usagef("a machine client needs its id: pass --client-id, or set %s", envClientID)
	}
	secret, err := l.readSecret(value(getenv, envClientSecret))
	l.clientSecret = credential.Secret(secret)
	return err
}

// readSecret reads the secret from standard input when asked to, else takes the one of the
// environment.
func (l *loginRun) readSecret(fromEnv string) (string, error) {
	secret := fromEnv
	if l.options.clientSecretStdin {
		in := l.session.streams.In
		if in == nil {
			return "", clierr.Usagef("there is no standard input to read the client secret from")
		}
		data, err := io.ReadAll(io.LimitReader(in, maxSecret))
		if err != nil {
			return "", clierr.Usagef("the client secret could not be read from standard input: %v", err)
		}
		// A secret written by echo or from a file ends in a line break that is not part of it.
		// Nothing on standard input leaves the secret of the environment, as the flag's help says.
		if read := strings.TrimRight(string(data), "\r\n"); read != "" {
			secret = read
		}
	}
	if secret == "" {
		return "", clierr.Usagef("a machine client needs its secret: pass --client-secret-stdin and write it to standard input, "+
			"or set %s", envClientSecret)
	}
	return secret, nil
}

// mint signs the client in. There is no one to approve, so this is all there is to authorizing.
func (l *loginRun) mint(ctx context.Context) (auth.Tokens, error) {
	return auth.Mint(ctx, l.client(api.NoToken{}), l.clientID, l.clientSecret, loginClock.Now())
}

// warnShadowed says that a credential of the environment is used instead of the login just made.
func (l *loginRun) warnShadowed() {
	if name := envCredentialName(l.session.streams.Getenv); name != "" {
		say(l.cmd, "Warning: %s is set, so it is used instead of this login. Unset it to use the login.", name)
	}
}

// actsAs says whose accounts a machine client reaches, which is the one thing about it to know.
func (l *loginRun) actsAs(tokens auth.Tokens) {
	if !l.options.clientCredentials {
		return
	}
	say(l.cmd, "This client acts as %s: every call is limited to the accounts that user manages.", describe(auth.IdentityOf(tokens.AccessToken.Reveal())))
}
