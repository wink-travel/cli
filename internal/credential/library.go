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
	if socket := busSocket(getenv("XDG_RUNTIME_DIR"), systemDir); socket != "" {
		return "unix:path=" + dbus.EscapeBusAddressValue(socket), nil
	}
	content, err := os.ReadFile(filepath.Join(systemDir, "dbus-session")) //nolint:gosec // a fixed place under /run/user
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("the session bus cannot be found: %w", err)
	}
	address, found := strings.CutPrefix(string(content), busVariable+"=")
	if !found {
		return "", errors.New("the session bus cannot be found: dbus-session holds no address")
	}
	return strings.TrimRight(address, "\r\n"), nil
}

// busSocket returns the bus socket of the first directory where one can be seen. Failing that, it
// returns one that is not certainly missing, so that connecting reports what is wrong with it.
func busSocket(dirs ...string) string {
	doubtful := ""
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		socket := filepath.Join(dir, "bus")
		switch _, err := os.Stat(socket); {
		case err == nil:
			return socket
		case !errors.Is(err, fs.ErrNotExist) && doubtful == "":
			doubtful = socket
		}
	}
	return doubtful
}

// call runs one library call, which cannot be stopped: a late one is abandoned and ends with the
// process.
func (k *libraryKeyring) call(ctx context.Context, op func() (string, error)) (string, error) {
	if err := k.available(); err != nil {
		return "", err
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
