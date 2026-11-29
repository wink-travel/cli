package credential

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestInspect(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	for _, id := range []string{"", "nonsense", profileA} {
		if got, found, err := store.Inspect(ctx, id); err != nil || found || got.AccessToken != "" {
			t.Errorf("%q: %v, %v", id, found, err)
		}
	}
	if err := store.Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	// Whatever servers it was made against.
	got, found, err := store.Inspect(ctx, profileA)
	if err != nil || !found || !sameLogin(got, testLogin()) {
		t.Errorf("%v, %v", found, err)
	}
	f.keyring.fail = errors.New("locked")
	_, _, err = store.Inspect(ctx, profileA)
	code(t, err, clierr.General, "locked")
	f.keyring.fail = ErrNoKeychain
	_, _, err = store.Inspect(ctx, profileA)
	code(t, err, clierr.General, "not available")
	f.keyring.fail = nil
	delete(f.keyring.items, profileA)
	if _, found, err := store.Inspect(ctx, profileA); err != nil || found {
		t.Errorf("a lost key: %v, %v", found, err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, profileA), []byte(`{"version":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Inspect(ctx, profileA)
	code(t, err, clierr.General, "newer")
}

func TestProbe(t *testing.T) {
	failing := errors.New("locked")
	tests := []struct {
		name     string
		fail     error
		insecure bool
		ok       bool
	}{
		{"working", nil, false, true},
		{"no keychain", ErrNoKeychain, false, true},
		{"failing", failing, false, false},
		{"failing but plain asked for", failing, true, true},
	}
	for _, tt := range tests {
		f := newFixture(t)
		f.keyring.fail = tt.fail
		err := f.store(tt.insecure).Probe(ctx)
		if (err == nil) != tt.ok || len(f.warnings) != 0 || len(f.keyring.items) != 0 {
			t.Errorf("%s: %v, %v, %d keys", tt.name, err, f.warnings, len(f.keyring.items))
		}
		if entries, readErr := os.ReadDir(f.dir); readErr == nil && len(entries) != 0 {
			t.Errorf("%s: left %v", tt.name, entries)
		}
	}
	code(t, NewStore(Options{Keyring: newMemory()}).Probe(ctx), clierr.General, "WINK_CONFIG_DIR")
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	k := newMemory()
	code(t, NewStore(Options{Dir: filepath.Join(file, "c"), Keyring: k}).Probe(ctx), clierr.General)
}

func TestProtection(t *testing.T) {
	f := newFixture(t)
	if got := f.store(false).Protection(profileA); got != "" {
		t.Errorf("none: %q", got)
	}
	for insecure, want := range map[bool]string{false: "keychain", true: "file"} {
		if err := f.store(insecure).Save(ctx, profileA, testLogin()); err != nil {
			t.Fatal(err)
		}
		if got := f.store(false).Protection(profileA); got != want {
			t.Errorf("insecure %v: %q", insecure, got)
		}
	}
	if got := f.store(false).Protection("bad"); got != "" {
		t.Errorf("bad id: %q", got)
	}
}
