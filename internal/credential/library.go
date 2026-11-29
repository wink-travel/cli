package credential

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"
)

const serviceUnknown = "org.freedesktop.DBus.Error.ServiceUnknown"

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
		available = func() bool { return hasSessionBus(getenv) }
	}
	return &libraryKeyring{get: keyring.Get, set: keyring.Set, remove: keyring.Delete, available: available, limit: keychainLimit}
}

// hasSessionBus reports whether a D-Bus session bus is already running. Without this check the
// library would start one.
func hasSessionBus(getenv func(string) string) bool {
	if address := getenv("DBUS_SESSION_BUS_ADDRESS"); address != "" && !strings.HasPrefix(address, "autolaunch:") {
		return true
	}
	runtimeDir := getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(runtimeDir, "bus"))
	return err == nil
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
