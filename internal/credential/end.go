package credential

import "context"

// End hands the login of the profile to last and removes it, both under the profile's lock, so that
// what last sees is what is removed. last is called once, when there is a login file: with the login,
// made against whatever servers, or with why it cannot be read. found says that there was a file,
// and removed that it is gone. An interrupt that arrives before last is called leaves everything.
func (s *Store) End(ctx context.Context, profileID string, last func(Login, error)) (found, removed bool, err error) {
	path, err := s.path(profileID)
	// No id or nowhere to keep logins: there is none. Every save takes the lock and leaves its file.
	if err != nil || !exists(path) && !exists(path+".lock") {
		return false, false, nil
	}
	unlock, err := lock(ctx, path)
	if err != nil {
		return false, false, err
	}
	defer unlock()
	found = exists(path)
	var login Login
	var unread error
	if found {
		login, unread = s.anyHosts(ctx, profileID, path)
	}
	// A free lock is taken also after an interrupt, and a keychain prompt may be what was interrupted.
	if err := ctx.Err(); err != nil {
		return found, false, err
	}
	if found {
		last(login, unread)
	}
	// What has been handed over is removed also when an interrupt has arrived meanwhile.
	err = s.remove(context.WithoutCancel(ctx), profileID, path)
	return found, found && !exists(path), err
}

// Stored reports whether the profile has a login file, readable or not.
func (s *Store) Stored(profileID string) bool {
	path, err := s.path(profileID)
	return err == nil && exists(path)
}

// anyHosts reads the login of the profile, whatever servers it was made against.
func (s *Store) anyHosts(ctx context.Context, profileID, path string) (Login, error) {
	data, err := content(path)
	if err != nil {
		return Login{}, err
	}
	protection, err := protectionOf(data)
	if err != nil {
		return Login{}, failure("%v", err)
	}
	var key []byte
	if protection == protectionKeychain {
		if key, err = s.storedKey(ctx, profileID); err != nil {
			return Login{}, err
		}
	}
	login, err := decodeFile(profileID, data, key)
	if err != nil {
		return Login{}, failure("%v", err)
	}
	return login, nil
}
