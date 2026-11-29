package credential

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/procgroup"
)

const (
	securityPath = "/usr/bin/security"
	// itemNotFound is the exit status of security for errSecItemNotFound.
	itemNotFound = 44
)

type programResult struct {
	stdout, stderr string
	exit           int
}

type programRunner func(ctx context.Context, stdin string, args ...string) (programResult, error)

// runner runs the program at path, with the leading arguments before those of each call. The
// program is stopped when ctx ends.
func runner(path string, leading ...string) programRunner {
	return func(ctx context.Context, stdin string, args ...string) (programResult, error) {
		command := exec.CommandContext(ctx, path, append(append([]string{}, leading...), args...)...) //nolint:gosec // fixed program; arguments are checked
		var stdout, stderr bytes.Buffer
		command.Stdin, command.Stdout, command.Stderr = strings.NewReader(stdin), &stdout, &stderr
		command.WaitDelay = time.Second
		// An interrupt typed while a login is being saved must not reach the tool.
		procgroup.Detach(command)
		err := procgroup.Run(command)
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return programResult{stdout.String(), stderr.String(), exit.ExitCode()}, nil
		}
		return programResult{stdout: stdout.String(), stderr: stderr.String()}, err
	}
}

// securityKeyring is the macOS keychain, through Apple's security tool.
type securityKeyring struct {
	run   programRunner
	limit time.Duration
}

// call runs one security command. Its errors never hold standard output, where a key is printed.
func (k *securityKeyring) call(ctx context.Context, stdin string, args ...string) (programResult, error) {
	limited, cancel := context.WithTimeout(ctx, k.limit)
	defer cancel()
	result, err := k.run(limited, stdin, args...)
	switch {
	case errors.Is(limited.Err(), context.DeadlineExceeded):
		return programResult{}, noAnswer(ctx, k.limit)
	case errors.Is(err, fs.ErrNotExist):
		return programResult{}, ErrNoKeychain
	case err != nil:
		return programResult{}, fmt.Errorf("the keychain tool failed: %w", err)
	case result.exit == itemNotFound:
		return programResult{}, ErrNoEntry
	}
	return result, nil
}

func (k *securityKeyring) failure(action string, result programResult) error {
	return fmt.Errorf("the keychain refused to %s (exit status %d) %s", action, result.exit, strings.TrimSpace(result.stderr))
}

func (k *securityKeyring) Get(ctx context.Context, account string) (string, error) {
	if !accountForm.MatchString(account) {
		return "", errors.New("invalid keychain account")
	}
	result, err := k.call(ctx, "", "find-generic-password", "-s", keychainService, "-a", account, "-w")
	if err != nil {
		return "", err
	}
	if result.exit != 0 {
		return "", k.failure("read", result)
	}
	return strings.TrimRight(result.stdout, "\r\n"), nil
}

// Set passes the value on standard input, never as an argument, which other processes can see.
func (k *securityKeyring) Set(ctx context.Context, account, value string) error {
	if !accountForm.MatchString(account) || !valueForm.MatchString(value) {
		return errors.New("invalid keychain entry")
	}
	command := fmt.Sprintf("add-generic-password -U -s %s -a %s -w %s\n", keychainService, account, value)
	result, err := k.call(ctx, command, "-i")
	if err != nil {
		return err
	}
	if result.exit != 0 {
		// Standard error is left out: it could repeat the command.
		return fmt.Errorf("the keychain refused to write (exit status %d)", result.exit)
	}
	// The interactive mode of security does not always say when a command failed.
	stored, err := k.Get(ctx, account)
	if errors.Is(err, ErrNoEntry) || err == nil && stored != value {
		return errNotKept
	}
	return err
}

func (k *securityKeyring) Delete(ctx context.Context, account string) error {
	if !accountForm.MatchString(account) {
		return errors.New("invalid keychain account")
	}
	result, err := k.call(ctx, "", "delete-generic-password", "-s", keychainService, "-a", account)
	if err != nil {
		return err
	}
	if result.exit != 0 {
		return k.failure("delete", result)
	}
	return nil
}
