package credential

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/fsutil"
)

// ErrUnchanged is returned by the change of an Update that has nothing to write.
var ErrUnchanged = errors.New("the login is unchanged")

// discarded is a change that ends the login.
type discarded struct{ reason error }

func (d *discarded) Error() string { return d.reason.Error() }

// Discard is returned by the change of an Update to remove the login. Update then returns reason.
func Discard(reason error) error { return &discarded{reason} }

// Update changes the login in one step: no other process writes between reading and writing, so two
// refreshes cannot overwrite each other. The login keeps its protection and its hosts. change may
// return ErrUnchanged or Discard; any other error from it is returned as it is.
func (s *Store) Update(ctx context.Context, profileID string, hosts config.Hosts, change func(Login) (Login, error)) (Login, error) {
	path, err := s.path(profileID)
	if err != nil {
		return Login{}, err
	}
	unlock, err := lock(ctx, path)
	if err != nil {
		return Login{}, err
	}
	defer unlock()
	current, key, err := s.read(ctx, profileID, path, hosts)
	if err != nil {
		return Login{}, err
	}
	given := current
	given.Scopes = slices.Clone(current.Scopes)
	changed, err := change(given)
	var end *discarded
	switch {
	case errors.Is(err, ErrUnchanged):
		return current, nil
	case errors.As(err, &end):
		// An ended login is removed also when an interrupt has arrived.
		return Login{}, s.discard(context.WithoutCancel(ctx), profileID, path, end.reason)
	case err != nil:
		return Login{}, err
	case changed.Hosts != hosts:
		return Login{}, failure("an update cannot move a login to other servers")
	}
	if err := write(path, profileID, changed, key); err != nil {
		return Login{}, err
	}
	return changed, nil
}

// discard removes an ended login under its lock. A removal that fails is said along with reason, and
// keeps its exit code.
func (s *Store) discard(ctx context.Context, profileID, path string, reason error) error {
	err := s.remove(ctx, profileID, path)
	if err == nil {
		return reason
	}
	return &clierr.Error{Code: clierr.CodeOf(reason), Title: "Not logged in", Cause: reason,
		Detail: fmt.Sprintf("%v. %v. If anything is left of the login, %s.", reason, err, s.Remains(profileID))}
}

// trialSize is more than a login takes, tokens and all.
const trialSize = 16 << 10

// CanSave reports whether a login of the profile could be written, by writing and removing a
// temporary file where a save would. A full disk can still make empty files, so it is not empty.
func (s *Store) CanSave(profileID string) error {
	path, err := s.path(profileID)
	if err != nil {
		return err
	}
	trial, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err == nil {
		_, err = trial.Write(make([]byte, trialSize))
		if err == nil {
			err = trial.Sync()
		}
		err = errors.Join(err, trial.Close(), fsutil.Remove(trial.Name()))
	}
	if err != nil {
		return failure("the login cannot be saved: %v", err)
	}
	return nil
}
