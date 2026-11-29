package config

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gofrs/flock"
	"go.yaml.in/yaml/v3"

	"github.com/wink-travel/cli/internal/clierr"
)

const (
	lockTimeout = 10 * time.Second
	lockRetry   = 20 * time.Millisecond
	idBytes     = 16
)

// WithProfile returns f with the profile of that name added or replaced.
func (f File) WithProfile(name string, p Profile) File {
	profiles := maps.Clone(f.Profiles)
	if profiles == nil {
		profiles = map[string]Profile{}
	}
	profiles[name] = p
	return File{Active: f.Active, Profiles: profiles}
}

// Without returns f without the profile of that name.
func (f File) Without(name string) File {
	profiles := maps.Clone(f.Profiles)
	delete(profiles, name)
	return File{Active: f.Active, Profiles: profiles}
}

// WithActive returns f with name as the active profile.
func (f File) WithActive(name string) File {
	return File{Active: name, Profiles: f.Profiles}
}

// Update changes the file in one step: no other wink process writes between reading and writing,
// and a reader sees either the old content or the new. An error from change is returned as it is.
func Update(path string, change func(File) (File, error)) error {
	if path == "" {
		return &clierr.Error{Code: clierr.General, Title: "Config error",
			Detail: "there is nowhere to keep the config file: set WINK_CONFIG_DIR"}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fileError(path, "cannot create its directory: %v", err)
	}
	unlock, err := lock(path)
	if err != nil {
		return fileError(path, "cannot be locked: %v", err)
	}
	defer unlock()

	current, err := Load(path)
	if err != nil {
		return err
	}
	changed, err := change(current)
	if err != nil {
		return err
	}
	return save(path, changed)
}

func lock(path string) (unlock func(), err error) {
	lockFile := flock.New(path + ".lock")
	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()
	if _, err := lockFile.TryLockContext(ctx, lockRetry); err != nil {
		return nil, err
	}
	// The lock goes away with the process, so a failure to release it harms nothing.
	return func() { _ = lockFile.Unlock() }, nil
}

func save(path string, f File) error {
	// Never write what Load would refuse.
	valid, err := checked(f)
	if err != nil {
		return fileError(path, "not written: %v", err)
	}
	content, err := encode(withIDs(valid))
	if err != nil {
		return fileError(path, "cannot be encoded: %v", err)
	}
	target, err := writeTarget(path)
	if err != nil {
		return fileError(path, "cannot be written: %v", err)
	}
	if err := replaceFile(target, content); err != nil {
		return fileError(path, "cannot be written: %v", err)
	}
	return nil
}

// withIDs returns f with an id on every stored profile that has none.
func withIDs(f File) File {
	for _, name := range slices.Collect(maps.Keys(f.Profiles)) {
		if p := f.Profiles[name]; p.ID == "" {
			random := make([]byte, idBytes)
			// rand.Read never fails.
			_, _ = rand.Read(random)
			p.ID = hex.EncodeToString(random)
			f = f.WithProfile(name, p)
		}
	}
	return f
}

func encode(f File) ([]byte, error) {
	var content bytes.Buffer
	encoder := yaml.NewEncoder(&content)
	encoder.SetIndent(2)
	if err := encoder.Encode(f); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return content.Bytes(), nil
}

// writeTarget follows a symlinked config file, so that the link survives the rename.
func writeTarget(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if info.Mode()&fs.ModeSymlink == 0 {
		return path, nil
	}
	return filepath.EvalSymlinks(path)
}

// replaceFile writes a private temporary file beside path and renames it over path.
func replaceFile(path string, content []byte) (err error) {
	// CreateTemp creates the file with mode 0600.
	temp, err := os.CreateTemp(filepath.Dir(path), "config-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(temp.Name()))
		}
	}()
	_, err = temp.Write(content)
	if err == nil {
		err = temp.Sync()
	}
	if err = errors.Join(err, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
