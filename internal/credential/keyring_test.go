package credential

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"
)

const fakeValue = "c2VjcmV0LWtleS1ieXRlcw=="

type securityCall struct {
	stdin string
	args  []string
}

// fakeSecurity answers like /usr/bin/security, from memory.
type fakeSecurity struct {
	items    map[string]string
	calls    []securityCall
	exit     int
	stderr   string
	err      error
	ignoreWr bool
}

func (f *fakeSecurity) run(_ context.Context, stdin string, args ...string) (programResult, error) {
	f.calls = append(f.calls, securityCall{stdin, args})
	if f.err != nil {
		return programResult{}, f.err
	}
	if f.exit != 0 {
		return programResult{exit: f.exit, stderr: f.stderr, stdout: fakeValue}, nil
	}
	if args[0] == "-i" {
		fields := strings.Fields(stdin)
		if !f.ignoreWr {
			f.items[fields[5]] = fields[7]
		}
		return programResult{}, nil
	}
	account := args[4]
	value, ok := f.items[account]
	if !ok {
		return programResult{exit: 44, stderr: "The specified item could not be found in the keychain."}, nil
	}
	if args[0] == "delete-generic-password" {
		delete(f.items, account)
		return programResult{}, nil
	}
	return programResult{stdout: value + "\n"}, nil
}

func newFakeSecurity() (*fakeSecurity, Keyring) {
	f := &fakeSecurity{items: map[string]string{}}
	return f, &securityKeyring{run: f.run, limit: time.Second}
}

func TestSecurityBackend(t *testing.T) {
	ctx := context.Background()
	f, k := newFakeSecurity()
	if _, err := k.Get(ctx, profileA); !errors.Is(err, ErrNoEntry) {
		t.Errorf("missing: %v", err)
	}
	if err := k.Set(ctx, profileA, fakeValue); err != nil {
		t.Fatal(err)
	}
	if got, err := k.Get(ctx, profileA); err != nil || got != fakeValue {
		t.Errorf("%q, %v", got, err)
	}
	for _, call := range f.calls {
		if strings.Contains(strings.Join(call.args, " "), fakeValue) {
			t.Errorf("the key is in the arguments: %v", call.args)
		}
	}
	set := f.calls[1]
	if strings.Join(set.args, " ") != "-i" || set.stdin != "add-generic-password -U -s wink-cli -a "+profileA+" -w "+fakeValue+"\n" {
		t.Errorf("set = %+v", set)
	}
	if got := strings.Join(f.calls[0].args, " "); got != "find-generic-password -s wink-cli -a "+profileA+" -w" {
		t.Errorf("get = %q", got)
	}
	if err := k.Delete(ctx, profileA); err != nil {
		t.Error(err)
	}
	if err := k.Delete(ctx, profileA); !errors.Is(err, ErrNoEntry) {
		t.Errorf("delete missing: %v", err)
	}
}

func TestSecurityBackendFailures(t *testing.T) {
	ctx := context.Background()
	// A write that exits 0 and stores nothing is noticed by reading back.
	f, k := newFakeSecurity()
	f.ignoreWr = true
	if err := k.Set(ctx, profileA, fakeValue); err == nil || errors.Is(err, ErrNoEntry) || strings.Contains(err.Error(), fakeValue) {
		t.Errorf("silent write: %v", err)
	}

	f, k = newFakeSecurity()
	f.exit, f.stderr = 36, "User interaction is not allowed.\n"
	_, getErr := k.Get(ctx, profileA)
	for name, err := range map[string]error{"get": getErr, "set": k.Set(ctx, profileA, fakeValue), "delete": k.Delete(ctx, profileA)} {
		if err == nil || errors.Is(err, ErrNoEntry) || errors.Is(err, ErrNoKeychain) || !strings.Contains(err.Error(), "36") || strings.Contains(err.Error(), fakeValue) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !strings.Contains(getErr.Error(), "User interaction is not allowed.") {
		t.Errorf("no reason: %v", getErr)
	}

	f, k = newFakeSecurity()
	f.err = &fs.PathError{Op: "fork/exec", Path: securityPath, Err: fs.ErrNotExist}
	if _, err := k.Get(ctx, profileA); !errors.Is(err, ErrNoKeychain) {
		t.Errorf("no program: %v", err)
	}

	// Nothing that could change the command reaches it.
	f, k = newFakeSecurity()
	for _, bad := range [][2]string{{"x y", fakeValue}, {profileA, "a b"}, {profileA, "a\ndelete-keychain"}, {profileA, ""}, {"", fakeValue}} {
		if err := k.Set(ctx, bad[0], bad[1]); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := k.Get(ctx, "-x"); err == nil {
		t.Error("account accepted")
	}
	if err := k.Delete(ctx, "-x"); err == nil || len(f.calls) != 0 {
		t.Errorf("%v, %d calls", err, len(f.calls))
	}
}

// library answers every call with the same thing, apart from the checks a write is followed by.
func library(get func() (string, error)) *libraryKeyring {
	return &libraryKeyring{
		get:       func(string, string) (string, error) { return get() },
		set:       func(string, string, string) error { _, err := get(); return err },
		remove:    func(string, string) error { _, err := get(); return err },
		available: func() error { return nil },
		limit:     time.Second,
	}
}

func TestLibraryBackend(t *testing.T) {
	ctx := context.Background()
	unknown := dbus.Error{Name: "org.freedesktop.DBus.Error.ServiceUnknown"}
	locked := errors.New("failed to unlock correct collection")
	tests := []struct {
		name string
		err  error
		want error
	}{
		{"missing", keyring.ErrNotFound, ErrNoEntry},
		{"unsupported", keyring.ErrUnsupportedPlatform, ErrNoKeychain},
		{"no secret service", fmt.Errorf("session: %w", unknown), ErrNoKeychain},
		{"another bus error", dbus.Error{Name: "org.freedesktop.DBus.Error.NoReply"}, nil},
		{"locked", locked, nil},
	}
	for _, tt := range tests {
		k := library(func() (string, error) { return "", tt.err })
		_, getErr := k.Get(ctx, profileA)
		for call, err := range map[string]error{"get": getErr, "set": k.Set(ctx, profileA, fakeValue), "delete": k.Delete(ctx, profileA)} {
			known := errors.Is(err, ErrNoEntry) || errors.Is(err, ErrNoKeychain)
			if err == nil || tt.want != nil && !errors.Is(err, tt.want) || tt.want == nil && known {
				t.Errorf("%s %s: %v", tt.name, call, err)
			}
		}
	}
	k := library(func() (string, error) { return fakeValue, nil })
	removed := false
	k.remove = func(string, string) error { removed = true; return nil }
	k.get = func(string, string) (string, error) {
		if removed {
			return "", keyring.ErrNotFound
		}
		return fakeValue, nil
	}
	if got, err := k.Get(ctx, profileA); err != nil || got != fakeValue || k.Set(ctx, profileA, got) != nil || k.Delete(ctx, profileA) != nil {
		t.Errorf("%q, %v", got, err)
	}
}

func TestNoBusMeansNoKeychainAndNothingIsStarted(t *testing.T) {
	k := library(func() (string, error) { t.Error("the library was called"); return "", nil })
	k.available = func() error { return ErrNoKeychain }
	_, getErr := k.Get(context.Background(), profileA)
	for _, err := range []error{getErr, k.Set(context.Background(), profileA, fakeValue), k.Delete(context.Background(), profileA)} {
		if !errors.Is(err, ErrNoKeychain) {
			t.Errorf("%v", err)
		}
	}
}

// The address is looked for where the library would look, and handed to it, so that it never gets as
// far as starting a bus of its own.
func TestSessionBusAddress(t *testing.T) {
	files := func(names ...string) string {
		dir := t.TempDir()
		for _, name := range names {
			content := ""
			if name == "dbus-session" {
				content = "DBUS_SESSION_BUS_ADDRESS=unix:abstract=/tmp/dbus-x\n"
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	xdg, system, session, empty := files("bus"), files("bus"), files("dbus-session"), files()
	socket := func(dir string) string { return "unix:path=" + dbus.EscapeBusAddressValue(dir+"/bus") }
	tests := []struct {
		name      string
		vars      map[string]string
		systemDir string
		want      string
	}{
		{"the variable", map[string]string{"DBUS_SESSION_BUS_ADDRESS": "unix:path=/x", "XDG_RUNTIME_DIR": xdg}, system, "unix:path=/x"},
		{"an unusual runtime directory", map[string]string{"XDG_RUNTIME_DIR": xdg}, system, socket(xdg)},
		{"autolaunch is not followed", map[string]string{"DBUS_SESSION_BUS_ADDRESS": "autolaunch:", "XDG_RUNTIME_DIR": xdg}, empty, socket(xdg)},
		{"the system's directory without XDG", nil, system, socket(system)},
		{"an older session file", map[string]string{"XDG_RUNTIME_DIR": empty}, session, "unix:abstract=/tmp/dbus-x"},
		{"nothing", map[string]string{"XDG_RUNTIME_DIR": empty}, empty, ""},
		{"only autolaunch", map[string]string{"DBUS_SESSION_BUS_ADDRESS": "autolaunch:"}, empty, ""},
		{"a session file without an address", nil, files("other"), ""},
	}
	for _, tt := range tests {
		if got, err := sessionBusAddress(vars2(tt.vars), tt.systemDir); err != nil || got != tt.want {
			t.Errorf("%s: %q, %v, want %q", tt.name, got, err, tt.want)
		}
	}
	// A runtime directory that cannot be looked into must not hide a socket that can be seen.
	notADirectory := filepath.Join(files("file"), "file")
	if got, err := sessionBusAddress(vars2(map[string]string{"XDG_RUNTIME_DIR": notADirectory}), system); err != nil || got != socket(system) {
		t.Errorf("a bad runtime directory: %q, %v", got, err)
	}
	if got, err := sessionBusAddress(vars2(map[string]string{"XDG_RUNTIME_DIR": notADirectory}), empty); err != nil || got != socket(notADirectory) {
		t.Errorf("only a doubtful socket: %q, %v", got, err)
	}
	// A session file that cannot be used is a failure, not the absence of a keychain.
	unreadable := files()
	if err := os.Mkdir(filepath.Join(unreadable, "dbus-session"), 0o700); err != nil {
		t.Fatal(err)
	}
	garbled := files()
	if err := os.WriteFile(filepath.Join(garbled, "dbus-session"), []byte("nonsense"), 0o600); err != nil {
		t.Fatal(err)
	}
	emptyAddress := files()
	if err := os.WriteFile(filepath.Join(emptyAddress, "dbus-session"), []byte("DBUS_SESSION_BUS_ADDRESS=\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A socket that is only in doubt must not hide an address that can be read.
	if got, err := sessionBusAddress(vars2(map[string]string{"XDG_RUNTIME_DIR": notADirectory}), session); err != nil || got != "unix:abstract=/tmp/dbus-x" {
		t.Errorf("a doubtful socket beside a session file: %q, %v", got, err)
	}
	for _, dir := range []string{unreadable, garbled, emptyAddress} {
		got, err := sessionBusAddress(vars2(nil), dir)
		if got != "" || err == nil || errors.Is(err, ErrNoKeychain) {
			t.Errorf("%q, %v", got, err)
		}
	}
}

func TestTheLibraryIsHandedTheBusThatWasFound(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bus"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	set := map[string]string{}
	setenv := func(name, value string) error { set[name] = value; return nil }
	if err := useSessionBus(vars2(map[string]string{"XDG_RUNTIME_DIR": dir}), setenv, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if set["DBUS_SESSION_BUS_ADDRESS"] != "unix:path="+dbus.EscapeBusAddressValue(dir+"/bus") {
		t.Errorf("%v", set)
	}
	set = map[string]string{}
	if err := useSessionBus(vars2(map[string]string{"DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"}), setenv, t.TempDir()); err != nil || len(set) != 0 {
		t.Errorf("%v, %v", err, set)
	}
	if err := useSessionBus(vars2(nil), setenv, t.TempDir()); !errors.Is(err, ErrNoKeychain) || len(set) != 0 {
		t.Errorf("%v, %v", err, set)
	}
	err := useSessionBus(vars2(map[string]string{"XDG_RUNTIME_DIR": dir}), func(string, string) error { return errors.New("no") }, t.TempDir())
	if err == nil || errors.Is(err, ErrNoKeychain) {
		t.Errorf("a bus that cannot be handed over: %v", err)
	}
}

func vars2(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestKeychainCallsAreLimited(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	k := library(func() (string, error) { <-release; return "", nil })
	k.limit = 30 * time.Millisecond
	started := time.Now()
	if _, err := k.Get(context.Background(), profileA); err == nil || errors.Is(err, ErrNoKeychain) || errors.Is(err, ErrNoEntry) ||
		!strings.Contains(err.Error(), "did not answer") || time.Since(started) > time.Second {
		t.Errorf("%v after %v", err, time.Since(started))
	}
	// The program behind the macOS backend is stopped.
	s := &securityKeyring{limit: 100 * time.Millisecond, run: runner(os.Args[0], "-test.run=TestHelperProcess", "--")}
	t.Setenv("WINK_HELPER", "hang")
	started = time.Now()
	if _, err := s.Get(context.Background(), profileA); err == nil || !strings.Contains(err.Error(), "did not answer") || time.Since(started) > 5*time.Second {
		t.Errorf("%v after %v", err, time.Since(started))
	}
}

// TestHelperProcess stands in for /usr/bin/security when the tests run it as a program.
func TestHelperProcess(_ *testing.T) {
	switch os.Getenv("WINK_HELPER") {
	case "pgroup":
		printProcessGroup()
		os.Exit(0)
	case "hang":
		time.Sleep(time.Minute)
	case "echo":
		input, _ := io.ReadAll(os.Stdin)
		fmt.Print("out:" + string(input))
		fmt.Fprint(os.Stderr, "err:"+os.Args[len(os.Args)-1])
		os.Exit(3)
	}
}

func TestRunnerReportsOutputAndStatus(t *testing.T) {
	t.Setenv("WINK_HELPER", "echo")
	got, err := runner(os.Args[0], "-test.run=TestHelperProcess", "--")(context.Background(), "in", "last")
	if err != nil || got.exit != 3 || got.stdout != "out:in" || got.stderr != "err:last" {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := runner("/nonexistent/security")(context.Background(), ""); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%v", err)
	}
}

// System only chooses; nothing here calls a real keychain.
func TestSystemChoosesTheBackend(t *testing.T) {
	none := func(string) string { return "" }
	if _, ok := System("darwin", none).(*securityKeyring); !ok {
		t.Error("darwin")
	}
	if _, ok := System("linux", none).(*libraryKeyring); !ok {
		t.Error("linux")
	}
	windows, ok := System("windows", none).(*libraryKeyring)
	if !ok || windows.available() != nil {
		t.Error("windows")
	}
}
