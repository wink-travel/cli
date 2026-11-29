package credential

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

const (
	keychainService = "wink-cli"
	// keychainLimit leaves time to answer an unlock prompt and keeps an unattended run from
	// hanging.
	keychainLimit = time.Minute
)

// Keyring is a keychain that holds one value per account.
type Keyring interface {
	Get(ctx context.Context, account string) (string, error)
	Set(ctx context.Context, account, value string) error
	Delete(ctx context.Context, account string) error
}

// The two answers of a keychain that are not failures.
var (
	ErrNoEntry    = errors.New("the keychain has no such entry")
	ErrNoKeychain = errors.New("there is no keychain here")
)

// System returns the keychain of the platform goos.
func System(goos string, getenv func(string) string) Keyring {
	if goos == "darwin" {
		return &securityKeyring{run: runner(securityPath), limit: keychainLimit}
	}
	return newLibraryKeyring(goos, getenv)
}

var (
	accountForm = regexp.MustCompile(`^[0-9a-f]{32}$`)
	valueForm   = regexp.MustCompile(`^[A-Za-z0-9+/=]+$`)
)

var errNotKept = errors.New("the keychain did not keep what was written to it")

// noAnswer explains a call that ran out of time: the caller's, when that has ended, else the
// keychain's own limit.
func noAnswer(caller context.Context, limit time.Duration) error {
	if err := caller.Err(); err != nil {
		return fmt.Errorf("the keychain did not answer in time: %w", err)
	}
	return fmt.Errorf("the keychain did not answer within %s", limit)
}
