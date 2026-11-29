package config

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/fsutil"
)

const (
	lockTimeout = 10 * time.Second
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

// CheckWritable reports whether Update could write the file, without writing it, so that nothing
// is started that would end in a change that cannot be made.
func CheckWritable(path string) error {
	var checked error
	err := Update(path, func(f File) (File, error) {
		checked = probeWrite(path)
		return f, errNotWritten
	})
	if errors.Is(err, errNotWritten) {
		return checked
	}
	return err
}

// errNotWritten keeps Update from writing.
var errNotWritten = errors.New("only checking")

// probeWrite creates and removes a file where save would create its temporary one.
func probeWrite(path string) error {
	target, err := writeTarget(path)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(target), 0o700)
	}
	if err == nil {
		var trial *os.File
		if trial, err = os.CreateTemp(filepath.Dir(target), "check-*.tmp"); err == nil {
			err = errors.Join(trial.Close(), os.Remove(trial.Name()))
		}
	}
	if err != nil {
		return fileError(path, "cannot be written: %v", err)
	}
	return nil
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
	unlock, err := fsutil.Lock(context.Background(), path+".lock", lockTimeout)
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
	if err == nil {
		err = sameAsRead(path, target)
	}
	if err != nil {
		return fileError(path, "cannot be written: %v", err)
	}
	// The target of a link may be in a directory that does not exist yet.
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fileError(path, "cannot create the directory it links to: %v", err)
	}
	if err := fsutil.ReplaceFile(target, content); err != nil {
		return fileError(path, "cannot be written: %v", err)
	}
	return nil
}

// NewID returns a new profile id.
func NewID() string {
	random := make([]byte, idBytes)
	// rand.Read never fails.
	_, _ = rand.Read(random)
	return hex.EncodeToString(random)
}

// withIDs returns f with an id on every stored profile that has none.
func withIDs(f File) File {
	for _, name := range slices.Collect(maps.Keys(f.Profiles)) {
		if p := f.Profiles[name]; p.ID == "" {
			p.ID = NewID()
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
