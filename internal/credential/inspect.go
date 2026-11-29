package credential

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// Inspect returns the stored login of the profile whatever servers it was made against, for deciding
// what a new login may replace; its tokens are not to be used. A missing or unreadable login is not
// found. A keychain that fails, or a format this wink does not know, is an error.
func (s *Store) Inspect(ctx context.Context, profileID string) (Login, bool, error) {
	path, err := s.path(profileID)
	if err != nil {
		return Login{}, false, nil
	}
	data, err := content(path)
	if err != nil || data == nil {
		return Login{}, false, err
	}
	protection, err := protectionOf(data)
	if errors.Is(err, errNewerVersion) {
		return Login{}, false, failure("%v", err)
	}
	if err != nil {
		return Login{}, false, nil
	}
	var key []byte
	if protection == protectionKeychain {
		key, err = s.storedKey(ctx, profileID)
		if clierr.CodeOf(err) == clierr.AuthRequired {
			return Login{}, false, nil
		}
		if err != nil {
			return Login{}, false, err
		}
	}
	login, err := decodeFile(profileID, data, key)
	if err != nil {
		return Login{}, false, nil
	}
	return login, true, nil
}

// cleanupLimit is how long removing a trial login may take. It is a variable for the tests.
var cleanupLimit = 5 * time.Second

// Probe reports whether a new login could be saved, by saving and deleting a trial one by the same
// rules, so that nobody approves a login that would then be thrown away.
func (s *Store) Probe(ctx context.Context) error {
	options := s.options
	// The real save says what there is to say.
	options.Warn = nil
	trial := NewStore(options)
	id := config.NewID()
	path, err := trial.path(id)
	if err != nil {
		return err
	}
	saveErr := trial.Save(ctx, id, Login{Kind: Device})
	// A trial leaves nothing, however it ends: also when an interrupt arrived after a key was
	// written. A keychain that has stopped answering is not waited for as long again.
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupLimit)
	defer cancel()
	deleteErr := trial.Delete(cleanup, id)
	// A save and a delete leave the lock file of a login.
	_ = os.Remove(path + ".lock")
	if saveErr != nil {
		return saveErr
	}
	return deleteErr
}

// Protection says how the login of the profile is kept: "keychain", "file", or "" for no login.
func (s *Store) Protection(profileID string) string {
	path, err := s.path(profileID)
	if err != nil {
		return ""
	}
	data, err := content(path)
	if err != nil || data == nil {
		return ""
	}
	switch protection, err := protectionOf(data); {
	case err != nil:
		return ""
	case protection == protectionNone:
		return "file"
	default:
		return protectionKeychain
	}
}
