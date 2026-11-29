package credential

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"
)

const (
	serviceUnknown = "org.freedesktop.DBus.Error.ServiceUnknown"
	busVariable    = "DBUS_SESSION_BUS_ADDRESS"
)

// libraryKeyring is the Windows Credential Manager or the Linux Secret Service.
type libraryKeyring struct {
	get       func(service, account string) (string, error)
	set       func(service, account, value string) error
	remove    func(service, account string) error
	available func() error
	limit     time.Duration
}

func newLibraryKeyring(goos string, getenv func(string) string) *libraryKeyring {
	available := func() error { return nil }
	if goos == "linux" {
		available = func() error { return useSessionBus(getenv, os.Setenv, "/run/user/"+strconv.Itoa(os.Getuid())) }
	}
	return &libraryKeyring{get: keyring.Get, set: keyring.Set, remove: keyring.Delete, available: available, limit: keychainLimit}
}

// useSessionBus finds the running D-Bus session bus and hands its address to the library, which
// would otherwise look in fewer places and then start a bus of its own. ErrNoKeychain means that no
// bus is announced anywhere.
func useSessionBus(getenv func(string) string, setenv func(name, value string) error, systemDir string) error {
	address, err := sessionBusAddress(getenv, systemDir)
	switch {
	case err != nil:
		return err
	case address == "":
		return ErrNoKeychain
	case address == getenv(busVariable):
		return nil
	}
	if err := setenv(busVariable, address); err != nil {
		return fmt.Errorf("the session bus cannot be named to the keychain: %w", err)
	}
	return nil
}

// sessionBusAddress looks where a running bus is announced: the variable, the runtime directory, and
// then the places godbus knows under systemDir, which is /run/user/<uid>. "" means nowhere.
func sessionBusAddress(getenv func(string) string, systemDir string) (string, error) {
	if address := getenv(busVariable); address != "" && !strings.HasPrefix(address, "autolaunch:") {
		return address, nil
	}
	seen, doubtful := busSockets(getenv("XDG_RUNTIME_DIR"), systemDir)
	if seen != "" {
		return socketAddress(seen), nil
	}
	content, err := os.ReadFile(filepath.Join(systemDir, "dbus-session")) //nolint:gosec // a fixed place under /run/user
	if errors.Is(err, fs.ErrNotExist) {
		return socketAddress(doubtful), nil
	}
	if err != nil {
		return "", fmt.Errorf("the session bus cannot be found: %w", err)
	}
	address, found := strings.CutPrefix(string(content), busVariable+"=")
	if address = strings.TrimSpace(address); !found || address == "" {
		return "", errors.New("the session bus cannot be found: dbus-session holds no address")
	}
	return address, nil
}

// socketAddress is the bus address of a socket, or "" for none.
func socketAddress(socket string) string {
	if socket == "" {
		return ""
	}
	return "unix:path=" + dbus.EscapeBusAddressValue(socket)
}

// busSockets returns the bus socket of the first directory where one can be seen, and failing that
// the first that is not certainly missing, so that connecting can report what is wrong with it.
func busSockets(dirs ...string) (seen, doubtful string) {
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		socket := filepath.Join(dir, "bus")
		switch _, err := os.Stat(socket); {
		case err == nil:
			return socket, ""
		case !errors.Is(err, fs.ErrNotExist) && doubtful == "":
			doubtful = socket
		}
	}
	return "", doubtful
}

// call runs one library call, which cannot be stopped: a late one is abandoned and ends with the
// process.
func (k *libraryKeyring) call(ctx context.Context, op func() (string, error)) (string, error) {
	if err := k.available(); err != nil {
		return "", err
	}
	limited, cancel := context.WithTimeout(ctx, k.limit)
	defer cancel()
	type answer struct {
		value string
		err   error
	}
	done := make(chan answer, 1)
	go func() {
		value, err := op()
		done <- answer{value, err}
	}()
	select {
	case <-limited.Done():
		return "", noAnswer(ctx, k.limit)
	case got := <-done:
		return got.value, translate(got.err)
	}
}

func translate(err error) error {
	var busError dbus.Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, keyring.ErrNotFound):
		return ErrNoEntry
	case errors.Is(err, keyring.ErrUnsupportedPlatform), errors.As(err, &busError) && busError.Name == serviceUnknown:
		return ErrNoKeychain
	default:
		return fmt.Errorf("the keychain failed: %w", err)
	}
}

func (k *libraryKeyring) Get(ctx context.Context, account string) (string, error) {
	return k.call(ctx, func() (string, error) { return k.get(keychainService, account) })
}

// Set writes and reads back: on Linux the library reports success when its prompt was dismissed and
// nothing was written.
func (k *libraryKeyring) Set(ctx context.Context, account, value string) error {
	if _, err := k.call(ctx, func() (string, error) { return "", k.set(keychainService, account, value) }); err != nil {
		return err
	}
	stored, err := k.Get(ctx, account)
	if errors.Is(err, ErrNoEntry) || err == nil && stored != value {
		return errNotKept
	}
	return err
}

// Delete removes and looks again, for the same reason as Set.
func (k *libraryKeyring) Delete(ctx context.Context, account string) error {
	if _, err := k.call(ctx, func() (string, error) { return "", k.remove(keychainService, account) }); err != nil {
		return err
	}
	_, err := k.Get(ctx, account)
	switch {
	case errors.Is(err, ErrNoEntry):
		return nil
	case err == nil:
		return errors.New("the keychain did not remove the entry")
	}
	return err
}
