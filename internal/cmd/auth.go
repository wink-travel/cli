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
	scopes           []string
	noBrowser        bool
	insecureStorage  bool
	allowCustomHosts bool
}

// newAuthCommand returns "wink auth".
func newAuthCommand(info version.Info, s *session) *cobra.Command {
	group := &cobra.Command{Use: "auth", Short: "Sign in, check who you are, and sign out"}
	var options loginOptions
	login := &cobra.Command{
		Use:   "login",
		Short: "Log in with a code approved in a browser",
		Args:  cobra.NoArgs,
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
	flags.BoolVar(&options.allowCustomHosts, "allow-custom-hosts", false, "send a Wink login to hosts that are not Wink's own")
	group.AddCommand(login, newStatusCommand(info, s), newTokenCommand(info, s), newLogoutCommand(info, s))
	return group
}
