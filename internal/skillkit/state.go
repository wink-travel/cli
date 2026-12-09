package skillkit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
)

// ManifestFile is the name of the install manifest inside an installed skill directory.
const ManifestFile = ".wink-skill.json"

const manifestSchema = 1

// Manifest records what was installed, so later runs can tell an untouched install from an edited one.
type Manifest struct {
	Schema       int               `json:"schema"`
	Name         string            `json:"name"`
	SkillVersion string            `json:"skillVersion"`
	CLIVersion   string            `json:"cliVersion"`
	Files        map[string]string `json:"files"`
}

// State is the install state of a skill at a destination.
type State string

// The install states of a skill at a destination.
const (
	StateNotInstalled State = "not-installed"
	StateCurrent      State = "current"
	StateOutdated     State = "outdated"
	StateModified     State = "modified"
)

// Inspect reports the state of the skill s installed at dest. File hashes decide;
// the error is only for I/O failures other than absence.
func Inspect(dest string, s Skill) (State, error) {
	info, err := os.Lstat(dest)
	if errors.Is(err, fs.ErrNotExist) {
		return StateNotInstalled, nil
	}
	if err != nil {
		return "", fmt.Errorf("inspect %s: %w", dest, err)
	}
	if !info.IsDir() { // also true for a symlink, which Lstat does not follow
		return StateModified, nil
	}

	m, ok, err := readManifest(dest)
	if err != nil {
		return "", err
	}
	if !ok || m.Name != s.Name || m.Schema != manifestSchema {
		return StateModified, nil
	}

	if versionNewer(m.SkillVersion, s.Version) {
		return StateModified, nil // installed by a newer wink: never reported outdated, so it is not downgraded
	}

	onDisk, clean, err := hashTree(dest)
	if err != nil {
		return "", err
	}
	if !clean || !maps.Equal(onDisk, m.Files) {
		return StateModified, nil
	}
	if maps.Equal(m.Files, s.Hashes()) {
		return StateCurrent, nil
	}
	return StateOutdated, nil
}

// HasManifest reports whether dest is a real directory holding a wink manifest for the skill called
// name (of any schema), as opposed to a directory or symlink that wink did not write.
func HasManifest(dest, name string) bool {
	if !isRealDir(dest) {
		return false
	}
	data, err := os.ReadFile(filepath.Join(dest, ManifestFile)) //nolint:gosec // a path wink builds from the install targets, not user-supplied file content
	if err != nil {
		return false
	}
	var head struct {
		Schema int    `json:"schema"`
		Name   string `json:"name"`
	}
	return json.Unmarshal(data, &head) == nil && head.Schema >= manifestSchema && head.Name == name
}

// InstalledByNewerWink reports whether dest holds a manifest written by a newer wink: one whose
// schema is newer than this wink knows, or whose skill version is greater than that of s.
func InstalledByNewerWink(dest string, s Skill) bool {
	data, err := os.ReadFile(filepath.Join(dest, ManifestFile)) //nolint:gosec // a path wink builds from the install targets, not user-supplied file content
	if err != nil {
		return false
	}
	// Only the schema is decoded, so a newer manifest whose other fields changed shape is still recognised.
	var head struct {
		Schema       int    `json:"schema"`
		Name         string `json:"name"`
		SkillVersion string `json:"skillVersion"`
	}
	if json.Unmarshal(data, &head) != nil {
		return false
	}
	return head.Schema > manifestSchema || (head.Schema == manifestSchema && head.Name == s.Name && versionNewer(head.SkillVersion, s.Version))
}

// readManifest returns ok=false when the manifest is missing or cannot be parsed.
func readManifest(dest string) (Manifest, bool, error) {
	data, err := os.ReadFile(filepath.Join(dest, ManifestFile)) //nolint:gosec // a path wink builds from the install targets, not user-supplied file content
	if errors.Is(err, fs.ErrNotExist) {
		return Manifest{}, false, nil
	}
	if err != nil {
		return Manifest{}, false, fmt.Errorf("read manifest in %s: %w", dest, err)
	}
	var m Manifest
	if json.Unmarshal(data, &m) != nil {
		return Manifest{}, false, nil
	}
	return m, true, nil
}

// hashTree hashes every file under dir except the manifest. clean is false when
// the tree holds anything other than regular files and directories.
func hashTree(dir string) (hashes map[string]string, clean bool, err error) {
	hashes = map[string]string{}
	clean = true
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if rel == ManifestFile {
			return nil
		}
		if !d.Type().IsRegular() {
			clean = false
			return nil
		}
		data, err := os.ReadFile(p) //nolint:gosec // a path wink builds from the install targets, not user-supplied file content
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		hashes[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("hash %s: %w", dir, err)
	}
	return hashes, clean, nil
}
