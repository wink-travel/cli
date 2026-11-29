package cmd

import (
	"runtime"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/credential"
)

// systemKeyring is replaced by the tests, which must not reach a real keychain.
var systemKeyring = credential.System

// credentials returns the store of the logins.
func (s *session) credentials(cmd *cobra.Command) *credential.Store {
	return credential.NewStore(credential.Options{
		Dir:     credential.Dir(runtime.GOOS, s.streams.Getenv),
		Keyring: systemKeyring(runtime.GOOS, s.streams.Getenv),
		Warn:    func(warning string) { say(cmd, "Warning: %s", warning) },
	})
}

// deleteLogin removes the login of a profile that no longer exists. The profile is gone already, so
// a failure is only a warning.
func (s *session) deleteLogin(cmd *cobra.Command, profileID string) {
	if profileID == "" {
		return
	}
	if err := s.credentials(cmd).Delete(cmd.Context(), profileID); err != nil {
		say(cmd, "Warning: %v", err)
	}
}
