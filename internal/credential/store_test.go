package credential

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// memoryKeyring is a keychain in memory that can be told to fail.
type memoryKeyring struct {
	mu                  sync.Mutex
	items               map[string]string
	fail                error
	gets, sets, deletes int
}

func newMemory() *memoryKeyring { return &memoryKeyring{items: map[string]string{}} }

func (m *memoryKeyring) Get(_ context.Context, account string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gets++
	if m.fail != nil {
		return "", m.fail
	}
	value, ok := m.items[account]
	if !ok {
		return "", ErrNoEntry
	}
	return value, nil
}

func (m *memoryKeyring) Set(_ context.Context, account, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sets++
	if m.fail != nil {
		return m.fail
	}
	m.items[account] = value
	return nil
}

func (m *memoryKeyring) Delete(_ context.Context, account string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deletes++
	if m.fail != nil {
		return m.fail
	}
	if _, ok := m.items[account]; !ok {
		return ErrNoEntry
	}
	delete(m.items, account)
	return nil
}

type fixture struct {
	dir      string
	keyring  *memoryKeyring
	warnings []string
}

func newFixture(t *testing.T) *fixture {
	return &fixture{dir: filepath.Join(t.TempDir(), "credentials"), keyring: newMemory()}
}

func (f *fixture) store(insecure bool) *Store {
	return NewStore(Options{Dir: f.dir, Keyring: f.keyring, Insecure: insecure, Warn: func(w string) { f.warnings = append(f.warnings, w) }})
}

func (f *fixture) content(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(f.dir, profileA))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(content)
}

func (f *fixture) protection(t *testing.T) string {
	t.Helper()
	content := f.content(t)
	if content == "" {
		return ""
	}
	p, err := protectionOf([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func code(t *testing.T, err error, want int, parts ...string) {
	t.Helper()
	var e *clierr.Error
	if !errors.As(err, &e) || e.Code != want {
		t.Fatalf("err = %v, want exit %d", err, want)
	}
	for _, part := range parts {
		if !strings.Contains(e.Detail, part) {
			t.Errorf("%q does not mention %q", e.Detail, part)
		}
	}
	if leaks(e.Detail) || leaks(e.Title) {
		t.Errorf("the error holds a token: %q", e.Detail)
	}
}

var ctx = context.Background()

func TestSaveAndLoad(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	_, err := store.Load(ctx, profileA, testHosts)
	code(t, err, clierr.AuthRequired, "wink auth login")
	if err := store.Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load(ctx, profileA, testHosts)
	if err != nil || !sameLogin(got, testLogin()) {
		t.Errorf("%+v, %v", got, err)
	}
	if f.protection(t) != protectionKeychain || leaks(f.content(t)) || len(f.keyring.items) != 1 || len(f.warnings) != 0 {
		t.Errorf("%s, %d keys, %v", f.content(t), len(f.keyring.items), f.warnings)
	}
	key := f.keyring.items[profileA]
	if err := store.Save(ctx, profileA, testLogin()); err != nil || f.keyring.items[profileA] != key {
		t.Errorf("a second save changed the key: %v", err)
	}
	if runtime.GOOS != "windows" {
		for path, mode := range map[string]os.FileMode{f.dir: 0o700, filepath.Join(f.dir, profileA): 0o600} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
				t.Errorf("%s: %v, %v", path, info.Mode(), err)
			}
		}
	}
}

func TestHostsMustMatch(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	if err := store.Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	before := f.content(t)
	api, integrations, iam := testHosts, testHosts, testHosts
	api.API, integrations.Integrations, iam.IAM = "https://evil.test", "https://evil.test", "https://evil.test"
	for i, hosts := range []config.Hosts{api, integrations, iam} {
		got, err := store.Load(ctx, profileA, hosts)
		code(t, err, clierr.AuthRequired, "other servers")
		if got.AccessToken != "" || got.RefreshToken != "" {
			t.Errorf("%d: got a token", i)
		}
		_, err = store.Update(ctx, profileA, hosts, func(Login) (Login, error) { t.Error("change was called"); return Login{}, nil })
		code(t, err, clierr.AuthRequired)
	}
	if f.content(t) != before {
		t.Error("a mismatch changed the file")
	}
}

func TestProtectionChoice(t *testing.T) {
	failing := errors.New("the keychain failed: locked")
	states := map[string]error{"working": nil, "absent": ErrNoKeychain, "failing": failing}
	for state, fail := range states {
		for _, existing := range []string{"", protectionNone, protectionKeychain} {
			for _, requested := range []bool{false, true} {
				name := state + "/" + existing + "/" + strconv.FormatBool(requested)
				f := newFixture(t)
				if existing != "" {
					if err := f.store(existing == protectionNone).Save(ctx, profileA, testLogin()); err != nil {
						t.Fatal(err)
					}
				}
				before := f.content(t)
				f.keyring.fail = fail
				login := testLogin()
				login.Scopes = []string{"new"}
				err := f.store(requested).Save(ctx, profileA, login)

				want, warns := protectionKeychain, 0
				switch {
				case requested:
					want = protectionNone
				case state == "failing", state == "absent" && existing == protectionKeychain:
					want = ""
				case state == "absent":
					want, warns = protectionNone, 1
				}
				if want == "" {
					code(t, err, clierr.General, "WINK_INSECURE_STORAGE")
					if f.content(t) != before {
						t.Errorf("%s: the file changed", name)
					}
				} else if err != nil || f.protection(t) != want {
					t.Errorf("%s: %q, %v", name, f.protection(t), err)
				}
				if requested && existing == protectionKeychain && state == "failing" {
					warns = 1 // the old key could not be removed
				}
				if len(f.warnings) != warns {
					t.Errorf("%s: warnings %v", name, f.warnings)
				}
				if requested && state == "working" && len(f.keyring.items) != 0 {
					t.Errorf("%s: the key was left", name)
				}
			}
		}
	}
}

func TestAKeychainThatFailsOnWritingStoresNothing(t *testing.T) {
	f := newFixture(t)
	store := NewStore(Options{Dir: f.dir, Keyring: &failingWrites{newMemory()}})
	code(t, store.Save(ctx, profileA, testLogin()), clierr.General, "refused")
	if f.content(t) != "" {
		t.Error("something was written")
	}
}

type failingWrites struct{ *memoryKeyring }

func (failingWrites) Set(context.Context, string, string) error { return errors.New("refused") }

func TestLoadingWhenTheKeychainCannotHelp(t *testing.T) {
	tests := []struct {
		name   string
		damage func(f *fixture)
		want   int
		part   string
	}{
		{"failing", func(f *fixture) { f.keyring.fail = errors.New("locked") }, clierr.General, "locked"},
		{"unseen", func(f *fixture) { f.keyring.fail = ErrNoKeychain }, clierr.General, "not available"},
		{"key gone", func(f *fixture) { delete(f.keyring.items, profileA) }, clierr.AuthRequired, "log in again"},
		{"key garbled", func(f *fixture) { f.keyring.items[profileA] = "!!!" }, clierr.AuthRequired, "log in again"},
		{"key replaced", func(f *fixture) { f.keyring.items[profileA] = "AAAA" }, clierr.AuthRequired, "log in again"},
	}
	for _, tt := range tests {
		f := newFixture(t)
		if err := f.store(false).Save(ctx, profileA, testLogin()); err != nil {
			t.Fatal(err)
		}
		tt.damage(f)
		_, err := f.store(false).Load(ctx, profileA, testHosts)
		code(t, err, tt.want, tt.part)
		_, err = f.store(false).Update(ctx, profileA, testHosts, func(l Login) (Login, error) { return l, nil })
		code(t, err, tt.want, tt.part)
	}
}

func TestANewLoginReplacesAGarbledKey(t *testing.T) {
	f := newFixture(t)
	f.keyring.items[profileA] = "!!!"
	if err := f.store(false).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store(false).Load(ctx, profileA, testHosts); err != nil {
		t.Error(err)
	}
}

func TestUpdate(t *testing.T) {
	for _, insecure := range []bool{false, true} {
		f := newFixture(t)
		first := testLogin()
		first.Scopes = nil
		if err := f.store(insecure).Save(ctx, profileA, first); err != nil {
			t.Fatal(err)
		}
		want := f.protection(t)
		var wait sync.WaitGroup
		for range 10 {
			wait.Go(func() {
				// A store that did not ask for a plain file keeps what the login already has.
				_, err := f.store(false).Update(ctx, profileA, testHosts, func(l Login) (Login, error) {
					l.Scopes = append(l.Scopes, "x")
					return l, nil
				})
				if err != nil {
					t.Error(err)
				}
			})
		}
		wait.Wait()
		got, err := f.store(false).Load(ctx, profileA, testHosts)
		if err != nil || len(got.Scopes) != 10 || f.protection(t) != want {
			t.Errorf("insecure %v: %d, %q, %v", insecure, len(got.Scopes), f.protection(t), err)
		}

		before := f.content(t)
		refused := errors.New("refresh failed")
		if _, err := f.store(false).Update(ctx, profileA, testHosts, func(Login) (Login, error) { return Login{}, refused }); !errors.Is(err, refused) {
			t.Errorf("%v", err)
		}
		_, err = f.store(false).Update(ctx, profileA, testHosts, func(l Login) (Login, error) { l.Hosts.API = "https://evil.test"; return l, nil })
		code(t, err, clierr.General, "servers")
		if f.content(t) != before {
			t.Error("a refused update changed the file")
		}
	}
}

func TestUpdateWithoutALogin(t *testing.T) {
	f := newFixture(t)
	_, err := f.store(false).Update(ctx, profileA, testHosts, func(l Login) (Login, error) { return l, nil })
	code(t, err, clierr.AuthRequired)
}

func TestFirstSavesAtOnce(t *testing.T) {
	f := newFixture(t)
	var wait sync.WaitGroup
	for range 10 {
		wait.Go(func() {
			if err := NewStore(Options{Dir: f.dir, Keyring: f.keyring}).Save(ctx, profileA, testLogin()); err != nil {
				t.Error(err)
			}
		})
	}
	wait.Wait()
	if _, err := f.store(false).Load(ctx, profileA, testHosts); err != nil || f.keyring.sets != 1 {
		t.Errorf("%d keys written, %v", f.keyring.sets, err)
	}
}

func TestDelete(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	if err := store.Delete(ctx, profileA); err != nil || f.keyring.deletes != 0 {
		t.Errorf("nothing to delete: %v, %d keychain calls", err, f.keyring.deletes)
	}
	if err := store.Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, profileA); err != nil || f.content(t) != "" || len(f.keyring.items) != 0 {
		t.Errorf("%v, %q", err, f.content(t))
	}

	if err := f.store(true).Save(ctx, profileA, testLogin()); err != nil {
		t.Fatal(err)
	}
	f.keyring.fail = errors.New("locked")
	deletes := f.keyring.deletes
	// An earlier protected login may have left a key, so a plain one still looks for it.
	if err := store.Delete(ctx, profileA); err != nil || f.content(t) != "" || f.keyring.deletes != deletes+1 {
		t.Errorf("plain: %v", err)
	}

	for _, fail := range []error{errors.New("locked"), ErrNoKeychain} {
		f.keyring.fail = nil
		if err := store.Save(ctx, profileA, testLogin()); err != nil {
			t.Fatal(err)
		}
		f.keyring.fail = fail
		code(t, store.Delete(ctx, profileA), clierr.General, "key", "keychain")
		if f.content(t) != "" {
			t.Error("the login is still there")
		}
	}
}

func TestBadInputs(t *testing.T) {
	f := newFixture(t)
	store := f.store(false)
	for _, id := range []string{"", "..", "../" + profileA, "a/b", strings.ToUpper(profileA), profileA + "x"} {
		_, err := store.Load(ctx, id, testHosts)
		code(t, err, clierr.AuthRequired)
		code(t, store.Save(ctx, id, testLogin()), clierr.General)
		_, err = store.Update(ctx, id, testHosts, func(l Login) (Login, error) { return l, nil })
		code(t, err, clierr.General)
		code(t, store.Delete(ctx, id), clierr.General)
	}
	if _, err := os.Stat(f.dir); !errors.Is(err, os.ErrNotExist) || f.keyring.gets+f.keyring.sets+f.keyring.deletes != 0 {
		t.Errorf("something happened: %v", err)
	}

	nowhere := NewStore(Options{Keyring: newMemory()})
	_, err := nowhere.Load(ctx, profileA, testHosts)
	code(t, err, clierr.AuthRequired)
	code(t, nowhere.Save(ctx, profileA, testLogin()), clierr.General, "WINK_CONFIG_DIR")
	if err := nowhere.Delete(ctx, profileA); err != nil {
		t.Error(err)
	}
}

func TestDamagedFiles(t *testing.T) {
	tests := map[string]struct {
		content string
		load    int
		save    bool
	}{
		"empty":        {"", clierr.AuthRequired, true},
		"garbage":      {fakeAccess, clierr.AuthRequired, true},
		"newer format": {`{"version":2}`, clierr.General, false},
	}
	for name, tt := range tests {
		f := newFixture(t)
		if err := os.MkdirAll(f.dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.dir, profileA), []byte(tt.content), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := f.store(false).Load(ctx, profileA, testHosts)
		code(t, err, tt.load)
		err = f.store(false).Save(ctx, profileA, testLogin())
		if (err == nil) != tt.save {
			t.Errorf("%s: save %v", name, err)
		}
	}
}

func TestUnusableDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(Options{Dir: filepath.Join(file, "credentials"), Keyring: newMemory(), Insecure: true})
	code(t, store.Save(ctx, profileA, testLogin()), clierr.General)

	f := newFixture(t)
	if err := os.MkdirAll(filepath.Join(f.dir, profileA), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := f.store(false).Load(ctx, profileA, testHosts)
	code(t, err, clierr.General)
	code(t, f.store(false).Save(ctx, profileA, testLogin()), clierr.General)
}
