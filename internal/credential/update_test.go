package credential

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/fsutil"
)

func saved(t *testing.T, insecure bool) *fixture {
	t.Helper()
	f := newFixture(t)
	if err := f.store(insecure).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	return f
}

func entries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range list {
		names = append(names, entry.Name())
	}
	return names
}

func TestUpdateUnchanged(t *testing.T) {
	f := saved(t, false)
	before := f.content(t)
	got, err := f.store(false).Update(ctx, profileA, testHosts, func(Login) (Login, error) { return Login{}, ErrUnchanged })
	if err != nil || !sameLogin(got, testLogin()) || f.content(t) != before {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestUpdateDiscards(t *testing.T) {
	reason := &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: "the login has ended"}
	for _, insecure := range []bool{false, true} {
		f := saved(t, insecure)
		_, err := f.store(false).Update(ctx, profileA, testHosts, func(Login) (Login, error) { return Login{}, Discard(reason) })
		if err != reason { //nolint:errorlint // the very error that was given
			t.Errorf("insecure %v: %v", insecure, err)
		}
		if f.content(t) != "" || len(f.keyring.items) != 0 {
			t.Errorf("insecure %v: left %v, %d keys", insecure, entries(t, f.dir), len(f.keyring.items))
		}
	}
	f := saved(t, false)
	_, err := f.store(false).Update(ctx, profileA, testHosts, func(Login) (Login, error) {
		f.keyring.fail = errors.New("locked")
		return Login{}, Discard(reason)
	})
	code(t, err, clierr.AuthRequired, "the login has ended", "locked", "by hand")
}

func TestDiscardSurvivesCancel(t *testing.T) {
	f := saved(t, true)
	cancelled, cancel := context.WithCancel(ctx)
	defer cancel()
	reason := errors.New("ended")
	_, err := f.store(false).Update(cancelled, profileA, testHosts, func(Login) (Login, error) {
		cancel()
		return Login{}, Discard(reason)
	})
	if !errors.Is(err, reason) || f.content(t) != "" {
		t.Errorf("%v, %q", err, f.content(t))
	}
}

func TestCanSave(t *testing.T) {
	f := saved(t, true)
	before := len(entries(t, f.dir))
	if err := f.store(false).CanSave(profileA); err != nil || len(entries(t, f.dir)) != before {
		t.Errorf("%v, %v", err, entries(t, f.dir))
	}
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a directory cannot be made read-only")
	}
	if err := os.Chmod(f.dir, 0o500); err != nil { //nolint:gosec // read-only on purpose
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(f.dir, 0o700) }() //nolint:gosec // so that it can be removed
	code(t, f.store(false).CanSave(profileA), clierr.General, "cannot be saved")
}

// A profile is deleted only once, so an interrupt must not leave its login behind.
func TestDeleteWaitsForTheLockThroughACancel(t *testing.T) {
	f := saved(t, true)
	unlock, err := fsutil.Lock(ctx, filepath.Join(f.dir, profileA)+".lock", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(200*time.Millisecond, unlock)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := f.store(false).Delete(cancelled, profileA); err != nil || f.content(t) != "" {
		t.Errorf("%v, %q", err, f.content(t))
	}
}
