package credential

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/wink-travel/cli/internal/clierr"
)

// promptDismissed behaves like go-keyring when its prompt is dismissed: it reports success and does
// nothing.
func TestTheLibraryIsNotBelievedAboutWriting(t *testing.T) {
	kept := map[string]string{}
	ignore := false
	k := library(nil)
	k.set = func(_, account, value string) error {
		if !ignore {
			kept[account] = value
		}
		return nil
	}
	k.get = func(_, account string) (string, error) {
		value, ok := kept[account]
		if !ok {
			return "", keyring.ErrNotFound
		}
		return value, nil
	}
	k.remove = func(_, account string) error {
		if !ignore {
			delete(kept, account)
		}
		return nil
	}
	if err := k.Set(ctx, profileA, fakeValue); err != nil {
		t.Fatal(err)
	}
	ignore = true
	for name, err := range map[string]error{
		"a changed value not kept": k.Set(ctx, profileA, "b3RoZXI="),
		"a new value not kept":     k.Set(ctx, profileB, fakeValue),
		"an entry not removed":     k.Delete(ctx, profileA),
	} {
		if err == nil || errors.Is(err, ErrNoEntry) || errors.Is(err, ErrNoKeychain) {
			t.Errorf("%s: %v", name, err)
		}
	}
	ignore = false
	if err := k.Delete(ctx, profileA); err != nil {
		t.Error(err)
	}
}

func TestAKeyMadeForALoginThatIsNotWrittenIsRemoved(t *testing.T) {
	f := newFixture(t)
	// The file cannot be renamed over a directory.
	if err := os.MkdirAll(filepath.Join(f.dir, profileA, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	code(t, f.store(false).Save(ctx, profileA, testLogin()), clierr.General)
	if len(f.keyring.items) != 0 {
		t.Errorf("%d keys left", len(f.keyring.items))
	}

	// A key that was there before stays.
	f = newFixture(t)
	f.keyring.items[profileA] = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	if err := os.MkdirAll(filepath.Join(f.dir, profileA, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := f.store(false).Save(ctx, profileA, testLogin()); err == nil || len(f.keyring.items) != 1 {
		t.Errorf("%v, %d keys", err, len(f.keyring.items))
	}
}

func TestDeleteRemovesWhatEarlierSavesLeft(t *testing.T) {
	// A key that a switch to a plain file could not remove.
	f := newFixture(t)
	if err := f.store(false).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	f.keyring.fail = errors.New("locked")
	if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	f.keyring.fail, f.warnings = nil, nil
	if err := f.store(false).Delete(ctx, profileA); err != nil || len(f.keyring.items) != 0 || len(f.warnings) != 0 {
		t.Errorf("%v, %d keys, %v", err, len(f.keyring.items), f.warnings)
	}

	// A crash that left a key and a temporary file, and no login.
	f = newFixture(t)
	if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.dir, profileA)); err != nil {
		t.Fatal(err)
	}
	f.keyring.items[profileA] = "stray"
	temporary := filepath.Join(f.dir, profileA+"-123.tmp")
	other := filepath.Join(f.dir, profileB+"-123.tmp")
	for _, path := range []string{temporary, other} {
		if err := os.WriteFile(path, []byte(fakeRefresh), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.store(false).Delete(ctx, profileA); err != nil || len(f.keyring.items) != 0 {
		t.Errorf("%v, %d keys", err, len(f.keyring.items))
	}
	if _, err := os.Stat(temporary); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the temporary file is still there: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("another profile's file was removed: %v", err)
	}
}

func TestASaveClearsTemporaryFilesOfThisProfile(t *testing.T) {
	f := newFixture(t)
	if err := os.MkdirAll(f.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	temporary := filepath.Join(f.dir, profileA+"-9.tmp")
	if err := os.WriteFile(temporary, []byte(fakeRefresh), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.store(false).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(temporary); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%v", err)
	}
}

func TestDeleteWarnsWhenAnOldKeyCannotBeLookedFor(t *testing.T) {
	f := newFixture(t)
	if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	f.keyring.fail = errors.New("locked")
	if err := f.store(false).Delete(ctx, profileA); err != nil || f.content(t) != "" || len(f.warnings) != 1 {
		t.Errorf("%v, %v", err, f.warnings)
	}
}

// switching saves a plain login between the reading of the file and of its key.
type switching struct {
	*memoryKeyring
	once func()
}

func (s *switching) Get(c context.Context, account string) (string, error) {
	if once := s.once; once != nil {
		s.once = nil
		once()
	}
	return s.memoryKeyring.Get(c, account)
}

func TestALoginSwitchedWhileItIsReadIsStillFound(t *testing.T) {
	f := newFixture(t)
	if err := f.store(false).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	k := &switching{memoryKeyring: f.keyring}
	k.once = func() {
		if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
			t.Error(err)
		}
	}
	got, err := NewStore(Options{Dir: f.dir, Keyring: k}).Load(ctx, profileA, testHosts)
	if err != nil || !sameLogin(got, testLogin()) {
		t.Errorf("%v", err)
	}
}

// After a profile is gone nothing can find these again, so the warning has to say what they are.
func TestDeleteNamesWhatItCouldNotRemove(t *testing.T) {
	f := newFixture(t)
	if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	// A directory with something in it stands for a file that cannot be removed.
	temporary := filepath.Join(f.dir, profileA+"-1.tmp")
	if err := os.MkdirAll(filepath.Join(temporary, "held"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.keyring.fail = errors.New("locked")
	if err := f.store(false).Delete(ctx, profileA); err != nil {
		t.Fatal(err)
	}
	shown := strings.Join(f.warnings, "\n")
	for _, part := range []string{temporary, "by hand", "service wink-cli", "account " + profileA} {
		if !strings.Contains(shown, part) {
			t.Errorf("%q does not mention %q", shown, part)
		}
	}
}
