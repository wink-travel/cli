package specs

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
	"slices"
	"strings"
	"time"
)

const sourceName = "SOURCE.json"

var systemFiles = []string{".DS_Store", "Thumbs.db", "desktop.ini"}

// rename is replaced by a test of what happens when the file system refuses.
var rename = os.Rename

// removeAll likewise.
var removeAll = os.RemoveAll

// Source records where a committed copy came from. It holds no time of fetching, so that fetching
// the same specs again changes nothing.
type Source struct {
	Base         string    `json:"base"`
	Version      string    `json:"version"`
	LastModified time.Time `json:"lastModified"`
	// Files is the SHA-256 of each group's file.
	Files map[string]string `json:"files"`
}

func checksum(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func readSource(dir string) (Source, error) {
	var source Source
	content, err := os.ReadFile(filepath.Join(dir, sourceName)) //nolint:gosec // The caller names the directory.
	if err != nil {
		return source, err
	}
	if err := json.Unmarshal(content, &source); err != nil {
		return Source{}, fmt.Errorf("%s: %w", sourceName, err)
	}
	return source, nil
}

// Load reads the copy in dir and verifies it against its record. A directory without a record holds
// no copy.
func Load(dir string) (Source, map[string]Spec, error) {
	source, err := readSource(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return Source{}, map[string]Spec{}, nil
	}
	if err != nil {
		return Source{}, nil, err
	}
	loaded := map[string]Spec{}
	for _, group := range slices.Sorted(maps.Keys(source.Files)) {
		body, err := os.ReadFile(filepath.Join(dir, filepath.Base(group)+".json")) //nolint:gosec // As above.
		if err != nil {
			return Source{}, nil, fmt.Errorf("%s: %w", group, err)
		}
		if checksum(body) != source.Files[group] {
			return Source{}, nil, fmt.Errorf("%s.json does not match its checksum in %s", group, sourceName)
		}
		if loaded[group], err = Read(body); err != nil {
			return Source{}, nil, fmt.Errorf("%s: %w", group, err)
		}
	}
	return source, loaded, nil
}

// Write replaces the copy in dir with files, all or nothing. When every file is already there as it
// is, nothing is touched.
func Write(dir, base string, files []File) (bool, error) {
	source := Source{Base: base, Files: map[string]string{}}
	for _, f := range files {
		source.Version, source.Files[f.Group] = f.Spec.Version, checksum(f.Body)
		if f.LastModified.After(source.LastModified) {
			source.LastModified = f.LastModified.UTC()
		}
	}
	entries, err := replaceable(dir)
	if err != nil {
		return false, err
	}
	if upToDate(dir, entries, source) {
		return false, nil
	}
	return replace(dir, source, files)
}

// replaceable lists dir, and refuses one that holds anything but a copy of specs: it is removed as a
// whole.
func replaceable(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		// These come from looking at the folder, and go with it.
		if e.Type().IsRegular() && slices.Contains(systemFiles, e.Name()) {
			continue
		}
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".json") {
			return nil, fmt.Errorf("%s holds %s, so it is not a directory of specs", dir, e.Name())
		}
		names = append(names, e.Name())
	}
	if len(names) > 0 && !slices.Contains(names, sourceName) {
		return nil, fmt.Errorf("%s has files but no %s, so it is not a directory of specs", dir, sourceName)
	}
	return names, nil
}

// upToDate reports a copy that holds these files and says so. The date alone is not a change.
func upToDate(dir string, names []string, wanted Source) bool {
	recorded, err := readSource(dir)
	if err != nil || !maps.Equal(recorded.Files, wanted.Files) || recorded.Base != wanted.Base ||
		recorded.Version != wanted.Version || len(names) != len(wanted.Files)+1 {
		return false
	}
	_, _, err = Load(dir)
	return err == nil
}

// replace builds the new copy beside dir and swaps the two. It reports whether the new copy is in
// place, which it may be although clearing up afterwards failed.
func replace(dir string, source Source, files []File) (swapped bool, err error) {
	parent := filepath.Dir(filepath.Clean(dir))
	if err := os.MkdirAll(parent, 0o755); err != nil { //nolint:gosec // A directory of the repository.
		return false, err
	}
	work, err := os.MkdirTemp(parent, ".specs-*")
	if err != nil {
		return false, err
	}
	// The directory is kept when it holds the only copy of what was there before.
	keep := false
	defer func() {
		if !keep {
			err = errors.Join(err, removeAll(work))
		}
	}()
	next := filepath.Join(work, "next")
	if err := fill(next, source, files); err != nil {
		return false, err
	}
	old := filepath.Join(work, "old")
	if err := rename(dir, old); errors.Is(err, fs.ErrNotExist) {
		err := rename(next, dir)
		return err == nil, err
	} else if err != nil {
		return false, err
	}
	if err := rename(next, dir); err != nil {
		if back := rename(old, dir); back != nil {
			keep = true
			return false, fmt.Errorf("%w; the previous copy could not be put back and is in %s: %w", err, old, back)
		}
		return false, err
	}
	return true, nil
}

func fill(dir string, source Source, files []File) error {
	if err := os.Mkdir(dir, 0o755); err != nil { //nolint:gosec // A directory of the repository.
		return err
	}
	record, err := json.MarshalIndent(source, "", "  ")
	if err != nil {
		return err
	}
	contents := map[string][]byte{sourceName: append(record, '\n')}
	for _, f := range files {
		contents[f.Group+".json"] = f.Body
	}
	for name, body := range contents {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil { //nolint:gosec // Public files.
			return err
		}
	}
	return nil
}
