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
	available func() bool
	limit     time.Duration
}

func newLibraryKeyring(goos string, getenv func(string) string) *libraryKeyring {
	available := func() bool { return true }
	if goos == "linux" {
		available = func() bool { return useSessionBus(getenv, os.Setenv, "/run/user/"+strconv.Itoa(os.Getuid())) }
	}
	return &libraryKeyring{get: keyring.Get, set: keyring.Set, remove: keyring.Delete, available: available, limit: keychainLimit}
}

// useSessionBus finds the running D-Bus session bus and hands its address to the library, which
// would otherwise look in fewer places and then start a bus of its own.
func useSessionBus(getenv func(string) string, setenv func(name, value string) error, systemDir string) bool {
	address := sessionBusAddress(getenv, systemDir)
	if address == "" {
		return false
	}
	return address == getenv(busVariable) || setenv(busVariable, address) == nil
}

// sessionBusAddress looks where a running bus is announced: the variable, the runtime directory, and
// then the places godbus knows under systemDir, which is /run/user/<uid>.
func sessionBusAddress(getenv func(string) string, systemDir string) string {
	if address := getenv(busVariable); address != "" && !strings.HasPrefix(address, "autolaunch:") {
		return address
	}
	for _, dir := range []string{getenv("XDG_RUNTIME_DIR"), systemDir} {
		if dir == "" {
			continue
		}
		socket := filepath.Join(dir, "bus")
		// As in godbus, only a socket that is certainly missing counts as missing.
		if _, err := os.Stat(socket); !errors.Is(err, fs.ErrNotExist) {
			return "unix:path=" + dbus.EscapeBusAddressValue(socket)
		}
	}
	content, err := os.ReadFile(filepath.Join(systemDir, "dbus-session")) //nolint:gosec // a fixed place under /run/user
	if err != nil {
		return ""
	}
	address, found := strings.CutPrefix(string(content), busVariable+"=")
	if !found {
		return ""
	}
	return strings.TrimRight(address, "\r\n")
}

// call runs one library call, which cannot be stopped: a late one is abandoned and ends with the
// process.
func (k *libraryKeyring) call(ctx context.Context, op func() (string, error)) (string, error) {
	if !k.available() {
		return "", ErrNoKeychain
	}
	ctx, cancel := context.WithTimeout(ctx, k.limit)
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
	case <-ctx.Done():
		return "", noAnswer(k.limit)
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

func (k *libraryKeyring) Set(ctx context.Context, account, value string) error {
	_, err := k.call(ctx, func() (string, error) { return "", k.set(keychainService, account, value) })
	return err
}

func (k *libraryKeyring) Delete(ctx context.Context, account string) error {
	_, err := k.call(ctx, func() (string, error) { return "", k.remove(keychainService, account) })
	return err
}
