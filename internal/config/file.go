package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
)

// File is the content of the config file. Its methods return new values.
type File struct {
	Active   string             `yaml:"active_profile,omitempty"`
	Profiles map[string]Profile `yaml:"profiles,omitempty"`
}

// ActiveName is the name of the active profile.
func (f File) ActiveName() string {
	if f.Active == "" {
		return DefaultProfile
	}
	return f.Active
}

// Get returns the profile of that name. The default profile always exists.
func (f File) Get(name string) (Profile, bool) {
	p, ok := f.Profiles[name]
	return p, ok || name == DefaultProfile
}

// Names lists the profiles in order.
func (f File) Names() []string {
	names := slices.Collect(maps.Keys(f.Profiles))
	if _, ok := f.Profiles[DefaultProfile]; !ok {
		names = append(names, DefaultProfile)
	}
	slices.Sort(names)
	return names
}

// fileError reports a problem with the file itself, which is not a mistake in the command line.
func fileError(path, format string, a ...any) error {
	// The message may quote the file, so it is kept to one harmless line.
	detail := output.Sanitize(strings.Join(strings.Fields(fmt.Sprintf(format, a...)), " "))
	return &clierr.Error{Code: clierr.General, Title: "Config error", Detail: fmt.Sprintf("config file %s: %s", path, detail)}
}

// Load reads and checks the config file. No path, or no file, means nothing is configured.
func Load(path string) (File, error) {
	if path == "" {
		return File{}, nil
	}
	var content []byte
	err := whileBusy(runtime.GOOS, busyTimeout, func() (err error) {
		content, err = os.ReadFile(path) //nolint:gosec // the path is the user's own choice
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, fileError(path, "cannot be read: %v", err)
	}
	f, err := parse(content)
	if err != nil {
		return File{}, fileError(path, "%v", err)
	}
	return f, nil
}

func parse(content []byte) (File, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	var f File
	if err := decoder.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return File{}, describeDecodeError(err)
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return File{}, errors.New("it must hold only one document")
	}
	return checked(f)
}

var unknownField = regexp.MustCompile(`field (.*) not found in type config\.(File|Profile)`)

// describeDecodeError names an unknown key and the valid ones, in place of Go type names.
func describeDecodeError(err error) error {
	found := unknownField.FindStringSubmatch(err.Error())
	if found == nil {
		return errors.New(strings.ReplaceAll(err.Error(), "config.", ""))
	}
	valid := []string{"active_profile", "profiles"}
	if found[2] == "Profile" {
		valid = append([]string{"id"}, Keys()...)
	}
	return fmt.Errorf("unknown key %q: use one of %s", found[1], strings.Join(valid, ", "))
}

var profileID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// checked validates every name and value and returns the file with hosts in their canonical form.
func checked(f File) (File, error) {
	profiles := make(map[string]Profile, len(f.Profiles))
	owners := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(f.Profiles)) {
		p, err := checkedProfile(name, f.Profiles[name])
		if err != nil {
			return File{}, err
		}
		if p.ID != "" {
			if owner, taken := owners[p.ID]; taken {
				return File{}, fmt.Errorf("profiles %s and %s have the same id: remove one id line", owner, name)
			}
			owners[p.ID] = name
		}
		profiles[name] = p
	}
	// A name with no profile still loads, so that the commands that repair it can read the file;
	// Selected reports it.
	if f.Active != "" {
		if err := ValidateName(f.Active); err != nil {
			return File{}, fmt.Errorf("active_profile: %w", err)
		}
	}
	return File{Active: f.Active, Profiles: profiles}, nil
}

func checkedProfile(name string, p Profile) (Profile, error) {
	if err := ValidateName(name); err != nil {
		return Profile{}, err
	}
	if p.ID != "" && !profileID.MatchString(p.ID) {
		return Profile{}, fmt.Errorf("profile %s: id must be 32 hex digits", name)
	}
	for _, k := range Keys() {
		value, err := p.Value(k)
		if err != nil {
			return Profile{}, err
		}
		if value == "" {
			continue
		}
		if p, err = p.With(k, value); err != nil {
			return Profile{}, fmt.Errorf("profile %s: %s: %w", name, k, err)
		}
	}
	return p, nil
}
