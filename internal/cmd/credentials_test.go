package cmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/fsutil"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

// fakeKeyring stands in for the system keychain in every test of this package.
type fakeKeyring struct {
	fail    error
	items   map[string]string
	deleted []string
	// onSet runs when a key is written, and onGet before one is read.
	onSet, onGet, onDelete func()
}

func (f *fakeKeyring) Get(_ context.Context, account string) (string, error) {
	if f.onGet != nil {
		f.onGet()
	}
	if f.fail != nil {
		return "", f.fail
	}
	if value, ok := f.items[account]; ok {
		return value, nil
	}
	return "", credential.ErrNoEntry
}

func (f *fakeKeyring) Set(_ context.Context, account, value string) error {
	if f.onSet != nil {
		f.onSet()
	}
	if f.fail == nil {
		f.items[account] = value
	}
	return f.fail
}

func (f *fakeKeyring) Delete(ctx context.Context, account string) error {
	// A real keychain call does nothing for a command that has been stopped.
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.onDelete != nil {
		f.onDelete()
	}
	f.deleted = append(f.deleted, account)
	if f.fail == nil {
		delete(f.items, account)
	}
	return f.fail
}

var testKeyring = &fakeKeyring{items: map[string]string{}}

// No test may reach the real keychain of whoever runs it, open a real browser, or start the test binary
// to look for updates.
func TestMain(m *testing.M) {
	afterCommand = func(context.Context, version.Info, *cobra.Command, []string, output.IO) {}
	startLookup = func(string, string) error { return errors.New("a test did not replace the lookup") }
	systemKeyring = func(string, func(string) string) credential.Keyring { return testKeyring }
	openBrowser = func(string, ...string) error { return errors.New("a test did not replace the browser") }
	os.Exit(m.Run())
}

const loginID = "0123456789abcdef0123456789abcdef"

func TestDeletingAProfileDeletesItsLogin(t *testing.T) {
	for _, fail := range []error{nil, errors.New("locked")} {
		testKeyring.fail, testKeyring.deleted = fail, nil
		env := configDir(t, "profiles:\n  p:\n    id: "+loginID+"\n")
		file := filepath.Join(env["WINK_CONFIG_DIR"], "credentials", loginID)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(`{"version":1,"protection":"keychain","nonce":"AAAA","data":"AAAA"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		got := wink(t, env, "config", "configurations", "delete", "p")
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the login is still there: %v", err)
		}
		if len(testKeyring.deleted) != 1 || testKeyring.deleted[0] != loginID {
			t.Errorf("keychain: %v", testKeyring.deleted)
		}
		if warned := strings.Contains(got.stderr, "Warning: "); warned != (fail != nil) {
			t.Errorf("fail %v: %q", fail, got.stderr)
		}
		if _, ok := stored(t, env).Get("p"); ok {
			t.Error("the profile is still there")
		}
	}
	testKeyring.fail = nil
}

func TestDeletingAProfileWithoutALoginLeavesTheKeychainAlone(t *testing.T) {
	testKeyring.deleted = nil
	env := configDir(t, "profiles:\n  p:\n  q:\n    id: "+loginID+"\n")
	wink(t, env, "config", "configurations", "delete", "p")
	wink(t, env, "config", "configurations", "delete", "q")
	if len(testKeyring.deleted) != 0 {
		t.Errorf("%v", testKeyring.deleted)
	}
}

func TestAFailedLoginRemovalSaysWhatToRemove(t *testing.T) {
	testKeyring.fail = errors.New("locked")
	defer func() { testKeyring.fail = nil }()
	env := configDir(t, "profiles:\n  p:\n    id: "+loginID+"\n")
	file := filepath.Join(env["WINK_CONFIG_DIR"], "credentials", loginID)
	if err := os.MkdirAll(filepath.Join(file, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	got := wink(t, env, "config", "configurations", "delete", "p")
	for _, part := range []string{"Warning: ", file, "wink-cli", loginID, "by hand"} {
		if !strings.Contains(got.stderr, part) {
			t.Errorf("%q does not mention %q", got.stderr, part)
		}
	}
}

func TestABadInsecureStorageValueStopsBeforeAnythingIsDeleted(t *testing.T) {
	env := plus(configDir(t, "profiles:\n  p:\n"), "WINK_INSECURE_STORAGE", "maybe")
	got := invokeWith(false, env, "config", "configurations", "delete", "p")
	if got.code != 2 || !strings.Contains(got.stderr, "WINK_INSECURE_STORAGE") {
		t.Errorf("%+v", got)
	}
	if _, ok := stored(t, env).Get("p"); !ok {
		t.Error("the profile was deleted")
	}
}

// A profile is deleted only once, so an interrupt must leave nothing of its login behind: not while
// another process still holds the login, and not in the keychain.
func TestDeletingALoginSurvivesAnInterrupt(t *testing.T) {
	dir := t.TempDir()
	store := credential.NewStore(credential.Options{Dir: dir, Keyring: testKeyring})
	if err := store.Save(context.Background(), loginID, credential.Login{Kind: credential.Device}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, loginID)
	unlock, err := fsutil.Lock(context.Background(), file+".lock", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(200*time.Millisecond, unlock)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	var said strings.Builder
	command := &cobra.Command{}
	command.SetContext(cancelled)
	command.SetErr(&said)
	deleteLogin(command, store, loginID)
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the login is still there: %v", err)
	}
	if _, kept := testKeyring.items[loginID]; kept || said.Len() != 0 {
		t.Errorf("key kept %v, said %q", kept, said.String())
	}
}
