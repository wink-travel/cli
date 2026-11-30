package credential

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/fsutil"
)

// ending is what End said and what it handed over.
type ending struct {
	calls          int
	login          Login
	unread         error
	found, removed bool
	err            error
}

func end(ctx context.Context, store *Store, id string) ending {
	var e ending
	e.found, e.removed, e.err = store.End(ctx, id, func(login Login, unread error) {
		e.calls, e.login, e.unread = e.calls+1, login, unread
	})
	return e
}

func endable(t *testing.T) (*fixture, *Store) {
	t.Helper()
	f := newFixture(t)
	store := f.store(false)
	if err := store.Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	return f, store
}

// gone fails unless neither the login nor its key is left.
func gone(t *testing.T, f *fixture) {
	t.Helper()
	if f.content(t) != "" || len(f.keyring.items) != 0 {
		t.Errorf("left %d bytes and %d keys", len(f.content(t)), len(f.keyring.items))
	}
}

func TestEnd(t *testing.T) {
	f, store := endable(t)
	if !store.Stored(profileA) {
		t.Error("not stored")
	}
	got := end(ctx, store, profileA)
	if got.err != nil || !got.found || !got.removed || got.calls != 1 || got.unread != nil || !sameLogin(got.login, testLogin()) {
		t.Errorf("%+v", got)
	}
	gone(t, f)
	if store.Stored(profileA) {
		t.Error("still stored")
	}
}

func TestEndWithNothing(t *testing.T) {
	f := newFixture(t)
	for _, try := range []struct {
		store *Store
		id    string
	}{{f.store(false), ""}, {f.store(false), "nonsense"}, {f.store(false), profileA}, {NewStore(Options{Keyring: f.keyring}), profileA}} {
		if got := end(ctx, try.store, try.id); got.err != nil || got.found || got.removed || got.calls != 0 {
			t.Errorf("%q: %+v", try.id, got)
		}
		if try.store.Stored(try.id) {
			t.Errorf("%q is stored", try.id)
		}
	}
	if f.keyring.gets+f.keyring.deletes != 0 {
		t.Errorf("the keychain was used: %d, %d", f.keyring.gets, f.keyring.deletes)
	}
}

// End takes no hosts: a login for any servers is handed over.
func TestEndOtherHosts(t *testing.T) {
	f := newFixture(t)
	store := f.store(true)
	login := testLogin()
	login.Hosts = config.Preset("staging")
	if err := store.Save(ctx, profileA, login); err != nil {
		t.Fatal(err)
	}
	if got := end(ctx, store, profileA); got.err != nil || !got.removed || !sameLogin(got.login, login) {
		t.Errorf("%+v", got)
	}
}

func TestEndUnreadable(t *testing.T) {
	spoil := map[string]func(t *testing.T, f *fixture){
		"newer":   func(t *testing.T, f *fixture) { overwrite(t, f, `{"version":9}`) },
		"damaged": func(t *testing.T, f *fixture) { overwrite(t, f, "garbage") },
		"no key":  func(_ *testing.T, f *fixture) { delete(f.keyring.items, profileA) },
	}
	for name, damage := range spoil {
		f, store := endable(t)
		damage(t, f)
		if !store.Stored(profileA) {
			t.Errorf("%s: not stored", name)
		}
		got := end(ctx, store, profileA)
		if got.err != nil || !got.found || !got.removed || got.calls != 1 || got.unread == nil || got.login.RefreshToken != "" {
			t.Errorf("%s: %+v", name, got)
		}
		gone(t, f)
	}
}

func overwrite(t *testing.T, f *fixture, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, profileA), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestEndKeychainFails(t *testing.T) {
	f, store := endable(t)
	f.keyring.fail = errors.New("locked")
	got := end(ctx, store, profileA)
	if !got.found || !got.removed || got.calls != 1 || got.unread == nil || f.content(t) != "" {
		t.Errorf("%+v", got)
	}
	code(t, got.err, clierr.General, "key is still in the keychain")
}

// A login that cannot be removed is not said to be.
func TestEndCannotRemove(t *testing.T) {
	f := newFixture(t)
	if err := os.MkdirAll(filepath.Join(f.dir, profileA, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	got := end(ctx, f.store(false), profileA)
	if !got.found || got.removed || got.err == nil || got.calls != 1 || got.unread == nil {
		t.Errorf("%+v", got)
	}
}

func TestEndHoldsTheLock(t *testing.T) {
	_, store := endable(t)
	updated := make(chan error, 1)
	_, _, err := store.End(ctx, profileA, func(Login, error) {
		go func() {
			_, err := store.Update(ctx, profileA, testHosts, func(l Login) (Login, error) { return l, nil })
			updated <- err
		}()
		select {
		case err := <-updated:
			updated <- err
			t.Error("an update ran while the login was being ended")
		case <-time.After(200 * time.Millisecond):
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	code(t, <-updated, clierr.AuthRequired)
}

func TestEndAfterInterrupt(t *testing.T) {
	f, store := endable(t)
	stopped, stop := context.WithCancel(ctx)
	found, removed, err := store.End(stopped, profileA, func(Login, error) { stop() })
	if err != nil || !found || !removed {
		t.Errorf("%v, %v, %v", found, removed, err)
	}
	gone(t, f)
}

func TestEndWaitingIsInterrupted(t *testing.T) {
	f, store := endable(t)
	unlock, err := fsutil.Lock(ctx, filepath.Join(f.dir, profileA)+".lock", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	waiting, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	got := end(waiting, store, profileA)
	if !errors.Is(got.err, context.DeadlineExceeded) || got.removed || got.calls != 0 || !strings.Contains(f.content(t), "keychain") {
		t.Errorf("%+v", got)
	}
}
