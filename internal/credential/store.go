package credential

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/fsutil"
)

const (
	// lockTimeout outlasts a keychain prompt and a token refresh by another process.
	lockTimeout = 3 * time.Minute
	// insecureHint is how the person asks for a plain file.
	insecureHint = "set WINK_INSECURE_STORAGE=1"
)

// Options configure a Store.
type Options struct {
	// Dir holds one file per profile; "" when there is nowhere to keep logins.
	Dir     string
	Keyring Keyring
	// Insecure keeps new logins in a plain file, as the person asked.
	Insecure bool
	// Warn tells the person something they should know.
	Warn func(string)
}

// Store keeps the logins of profiles, named by their random profile ids. A login is encrypted with a
// key held in the keychain, unless there is no keychain or a plain file was asked for.
type Store struct{ options Options }

// NewStore returns a Store.
func NewStore(options Options) *Store {
	if options.Warn == nil {
		options.Warn = func(string) {}
	}
	return &Store{options}
}

func notLoggedIn(detail string) error {
	return &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: detail}
}

func unusable() error {
	return notLoggedIn("the stored login cannot be read: log in again with \"wink auth login\"")
}

func failure(format string, a ...any) error {
	return &clierr.Error{Code: clierr.General, Title: "Credential error", Detail: fmt.Sprintf(format, a...)}
}

func (s *Store) path(profileID string) (string, error) {
	// The id is the name of a file, so it must be nothing but an id.
	if !accountForm.MatchString(profileID) {
		return "", failure("this profile has no valid id")
	}
	if s.options.Dir == "" {
		return "", failure("there is nowhere to keep logins: set WINK_CONFIG_DIR")
	}
	return filepath.Join(s.options.Dir, profileID), nil
}

// content returns the stored file, or nil when there is none.
func content(path string) ([]byte, error) {
	data, err := fsutil.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, failure("the stored login cannot be read: %v", err)
	}
	// Not nil, so that an empty file is not taken for a missing one.
	return append([]byte{}, data...), nil
}

// Load returns the login of the profile, for use with hosts. There is none unless it was made against
// exactly those.
func (s *Store) Load(ctx context.Context, profileID string, hosts config.Hosts) (Login, error) {
	path, err := s.path(profileID)
	if err != nil {
		return Login{}, notLoggedIn("not logged in: run \"wink auth login\"")
	}
	login, _, err := s.read(ctx, profileID, path, hosts)
	return login, err
}

// read returns the login and the key it is encrypted with, or a nil key for a plain file. A reader
// takes no lock, so when the login cannot be had and the file has changed meanwhile, as when another
// process saved it plain and removed the key, it is read once more.
func (s *Store) read(ctx context.Context, profileID, path string, hosts config.Hosts) (Login, []byte, error) {
	data, err := content(path)
	if err != nil {
		return Login{}, nil, err
	}
	login, key, err := s.decode(ctx, profileID, data, hosts)
	if err != nil {
		if again, readErr := content(path); readErr == nil && !bytes.Equal(again, data) {
			return s.decode(ctx, profileID, again, hosts)
		}
	}
	return login, key, err
}

// decode turns the content of a file, nil for none, into a login for hosts.
func (s *Store) decode(ctx context.Context, profileID string, data []byte, hosts config.Hosts) (Login, []byte, error) {
	if data == nil {
		return Login{}, nil, notLoggedIn("not logged in: run \"wink auth login\"")
	}
	protection, err := protectionOf(data)
	if errors.Is(err, errNewerVersion) {
		return Login{}, nil, failure("%v", err)
	}
	if err != nil {
		return Login{}, nil, unusable()
	}
	var key []byte
	if protection == protectionKeychain {
		if key, err = s.storedKey(ctx, profileID); err != nil {
			return Login{}, nil, err
		}
	}
	login, err := decodeFile(profileID, data, key)
	if err != nil {
		return Login{}, nil, unusable()
	}
	if login.Hosts != hosts {
		return Login{}, nil, notLoggedIn("the login of this profile was made against other servers: log in again for these")
	}
	return login, key, nil
}

// storedKey reads the key of an existing login. Only a working keychain without a usable key means
// the login is lost: otherwise logging in again could replace a good one.
func (s *Store) storedKey(ctx context.Context, profileID string) ([]byte, error) {
	encoded, err := s.options.Keyring.Get(ctx, profileID)
	switch {
	case errors.Is(err, ErrNoEntry):
		return nil, unusable()
	case errors.Is(err, ErrNoKeychain):
		return nil, failure("this login is protected by a keychain that is not available here")
	case err != nil:
		return nil, failure("%v", err)
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != keySize {
		return nil, unusable()
	}
	return key, nil
}

// lock makes the directory and holds the profile's lock, so that one process at a time changes its
// login.
func lock(ctx context.Context, path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, failure("cannot create the credentials directory: %v", err)
	}
	unlock, err := fsutil.Lock(ctx, path+".lock", lockTimeout)
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, failure("the login cannot be locked: %v", err)
	}
	return unlock, nil
}

// Save stores a new login, choosing how to protect it.
func (s *Store) Save(ctx context.Context, profileID string, login Login) error {
	path, err := s.path(profileID)
	if err != nil {
		return err
	}
	unlock, err := lock(ctx, path)
	if err != nil {
		return err
	}
	defer unlock()
	// What cannot be cleared away now is tried again when the profile is deleted.
	_ = removeTemporary(path)
	data, err := content(path)
	if err != nil {
		return err
	}
	// An unreadable file protects nothing; a newer one may, in a way unknown here.
	existing, err := protectionOf(data)
	if errors.Is(err, errNewerVersion) {
		return failure("%v: use that version, or delete %s", err, path)
	}
	var key []byte
	var made bool
	if !s.options.Insecure {
		if key, made, err = s.newKey(ctx, profileID, path, existing); err != nil {
			return err
		}
	}
	if err := write(path, profileID, login, key); err != nil {
		// A key made for a login that is not there would only be left behind.
		if made {
			s.removeOldKey(ctx, profileID)
		}
		return err
	}
	if s.options.Insecure && existing == protectionKeychain {
		s.removeOldKey(ctx, profileID)
	}
	return nil
}

// newKey returns the key to encrypt a new login with, the profile's own or one made now. A nil key
// means the login is to be written plain, there being no keychain.
func (s *Store) newKey(ctx context.Context, profileID, path, existing string) (key []byte, made bool, err error) {
	key, made, err = s.keychainKey(ctx, profileID)
	switch {
	case err == nil:
		return key, made, nil
	case !errors.Is(err, ErrNoKeychain):
		return nil, false, failure("%v; to keep the login in a plain file instead, "+insecureHint, err)
	case existing == protectionKeychain:
		// Never turn a protected login into a plain one unasked: this may only be cron or SSH.
		return nil, false, failure("the login of this profile is protected by a keychain that is not available here; " +
			"to replace it with a plain file, " + insecureHint)
	}
	s.options.Warn(fmt.Sprintf("There is no keychain here, so the login is saved unencrypted in %s. To silence this, %s.", path, insecureHint))
	return nil, false, nil
}

func (s *Store) keychainKey(ctx context.Context, profileID string) (key []byte, made bool, err error) {
	encoded, err := s.options.Keyring.Get(ctx, profileID)
	if err == nil {
		if key, decodeErr := base64.StdEncoding.DecodeString(encoded); decodeErr == nil && len(key) == keySize {
			return key, false, nil
		}
	} else if !errors.Is(err, ErrNoEntry) {
		return nil, false, err
	}
	key = make([]byte, keySize)
	// rand.Read never fails.
	_, _ = rand.Read(key)
	if err := s.options.Keyring.Set(ctx, profileID, base64.StdEncoding.EncodeToString(key)); err != nil {
		return nil, false, err
	}
	return key, true, nil
}

func (s *Store) removeOldKey(ctx context.Context, profileID string) {
	err := s.options.Keyring.Delete(ctx, profileID)
	if err != nil && !errors.Is(err, ErrNoEntry) && !errors.Is(err, ErrNoKeychain) {
		s.options.Warn(fmt.Sprintf("The old key could not be removed from the keychain: %v", err))
	}
}

func write(path, profileID string, login Login, key []byte) error {
	data, err := encodeFile(profileID, login, key)
	if err != nil {
		return failure("the login cannot be encoded: %v", err)
	}
	if err := fsutil.ReplaceFile(path, data); err != nil {
		return failure("the login cannot be saved: %v", err)
	}
	return nil
}

// Update changes the login in one step: no other process writes between reading and writing, so two
// refreshes cannot overwrite each other. The login keeps its protection and its hosts. An error from
// change is returned as it is.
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
	current.Scopes = slices.Clone(current.Scopes)
	changed, err := change(current)
	if err != nil {
		return Login{}, err
	}
	if changed.Hosts != hosts {
		return Login{}, failure("an update cannot move a login to other servers")
	}
	if err := write(path, profileID, changed, key); err != nil {
		return Login{}, err
	}
	return changed, nil
}

// Delete removes the login of the profile and whatever earlier saves of it left: temporary files and
// a key. For a profile that never saved a login the keychain is left alone.
func (s *Store) Delete(ctx context.Context, profileID string) error {
	if s.options.Dir == "" && accountForm.MatchString(profileID) {
		return nil
	}
	path, err := s.path(profileID)
	if err != nil {
		return err
	}
	// Every save takes the lock first and leaves its file, also one still under way.
	if !exists(path) && !exists(path+".lock") {
		return nil
	}
	unlock, err := lock(ctx, path)
	if err != nil {
		return err
	}
	defer unlock()
	if err := removeTemporary(path); err != nil {
		s.options.Warn(fmt.Sprintf("A temporary file of this login, which may hold a token, could not be removed: delete it by hand: %v", err))
	}
	data, err := content(path)
	if err != nil {
		return err
	}
	protection, protectionErr := protectionOf(data)
	protected := data != nil && (protectionErr != nil || protection != protectionNone)
	if err := fsutil.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return failure("the login cannot be removed: %v", err)
	}
	err = s.options.Keyring.Delete(ctx, profileID)
	switch {
	case err == nil, errors.Is(err, ErrNoEntry):
		return nil
	case protected:
		return failure("the login was removed, but its key is still in the keychain: %v", err)
	case !errors.Is(err, ErrNoKeychain):
		s.options.Warn(fmt.Sprintf("An old key of this login could not be looked for in the keychain: %v. If there is one, "+
			"remove the entry of service %s, account %s, by hand.", err, keychainService, profileID))
	}
	return nil
}

// Remains says where the login of a profile is, for someone who has to remove it by hand.
func (s *Store) Remains(profileID string) string {
	return fmt.Sprintf("delete %s by hand, and the keychain entry of service %s, account %s",
		filepath.Join(s.options.Dir, profileID), keychainService, profileID)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// removeTemporary removes what a save that was interrupted left beside path: a plain one holds a
// token. It is called under the lock, so no save is under way. The error names each file left.
func removeTemporary(path string) error {
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return err
	}
	prefix := filepath.Base(path) + "-"
	var left []error
	for _, entry := range entries {
		if name := entry.Name(); strings.HasPrefix(name, prefix) && strings.HasSuffix(name, ".tmp") {
			// The error of a removal names the file.
			left = append(left, fsutil.Remove(filepath.Join(filepath.Dir(path), name)))
		}
	}
	return errors.Join(left...)
}
