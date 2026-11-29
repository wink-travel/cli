package cmd

import (
	"context"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/credential"
)

// systemKeyring is replaced by the tests, which must not reach a real keychain.
var systemKeyring = credential.System

// credentials returns the store of the logins.
func (s *session) credentials(cmd *cobra.Command) (*credential.Store, error) {
	insecure, err := credential.Insecure(s.streams.Getenv)
	if err != nil {
		return nil, err
	}
	return credential.NewStore(credential.Options{
		Dir:      credential.Dir(runtime.GOOS, s.streams.Getenv),
		Keyring:  systemKeyring(runtime.GOOS, s.streams.Getenv),
		Insecure: insecure,
		Warn:     func(warning string) { say(cmd, "Warning: %s", warning) },
	}), nil
}

// deleteLogin removes the login of a profile that no longer exists. The profile is gone already, so
// a failure is only a warning.
func deleteLogin(cmd *cobra.Command, store *credential.Store, profileID string) {
	if profileID == "" {
		return
	}
	// The profile cannot be deleted again, so an interrupt does not stop this.
	if err := store.Delete(context.WithoutCancel(cmd.Context()), profileID); err != nil {
		// This is also the only chance to say what is left.
		say(cmd, "Warning: %v. If anything is left of its login, %s.", err, store.Remains(profileID))
	}
}
