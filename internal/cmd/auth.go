package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/browser"
	"github.com/wink-travel/cli/internal/version"
)

// These are replaced by the tests, which neither wait nor open anything.
var (
	loginClock  = auth.SystemClock()
	openBrowser = browser.Start
	lookupEnv   = os.LookupEnv
)

// loginOptions are the flags of "wink auth login".
type loginOptions struct {
	scopes            []string
	clientCredentials bool
	clientID          string
	clientSecretStdin bool
	noBrowser         bool
	insecureStorage   bool
	allowCustomHosts  bool
}

// newAuthCommand returns "wink auth".
func newAuthCommand(info version.Info, s *session) *cobra.Command {
	group := &cobra.Command{Use: "auth", Short: "Sign in, check who you are, and sign out"}
	var options loginOptions
	login := &cobra.Command{
		Use:   "login",
		Short: "Log in with a code approved in a browser, or as a machine client",
		Long: `Log in with a code approved in a browser, or, for CI and unattended agents, as a machine client.

A machine client is made under My Account -> Applications, where its scopes are chosen. Its tokens last
8 hours and are replaced by wink when they end. They act as the user who made the application: every call
is limited to the accounts that user manages.

The secret is read from standard input, never from a flag, so that it stays out of shell history and
process lists:

  wink auth login --client-credentials --client-id ID --client-secret-stdin < secret.txt

Without a login, WINK_CLIENT_ID and WINK_CLIENT_SECRET do the same for each command, and WINK_TOKEN uses a
bearer token as it is given. Of the three, WINK_TOKEN comes first, then the client of the environment, then
the stored login.`,
		Args: cobra.NoArgs,
		// It decides about the environment itself, which other commands only resolve.
		Annotations: map[string]string{settingsAnnotation: settingsFile},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return (&loginRun{cmd: cmd, session: s, info: info, options: options}).run(cmd.Context())
		},
	}
	flags := login.Flags()
	flags.StringSliceVar(&options.scopes, "scopes", nil, "permissions to ask for, comma separated (default all)")
	flags.BoolVar(&options.noBrowser, "no-browser", false, "do not open a browser")
	flags.BoolVar(&options.insecureStorage, "insecure-storage", false, "keep the login in an unencrypted file")
	flags.BoolVar(&options.clientCredentials, "client-credentials", false, "log in as a machine client instead of in a browser")
	flags.StringVar(&options.clientID, "client-id", "", "id of the machine client (default $WINK_CLIENT_ID)")
	flags.BoolVar(&options.clientSecretStdin, "client-secret-stdin", false, "read the client secret from standard input (default $WINK_CLIENT_SECRET)")
	flags.BoolVar(&options.allowCustomHosts, "allow-custom-hosts", false, "send a Wink login to hosts that are not Wink's own")
	group.AddCommand(login, newStatusCommand(info, s), newTokenCommand(info, s), newLogoutCommand(info, s))
	return group
}
