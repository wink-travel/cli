package generate

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/specs"
)

// Files returns the files of the table that the specs in specDir and the committed overrides give.
// The specs are those "make specs" wrote: an edited or missing one is refused.
func Files(specDir string) (map[string][]byte, error) {
	operations, err := Operations(specDir)
	if err != nil {
		return nil, err
	}
	return Render(operations)
}

// Operations are the operations that the specs in specDir and the committed overrides give.
func Operations(specDir string) ([]operation.Operation, error) {
	_, loaded, err := specs.Load(specDir)
	if err != nil {
		return nil, err
	}
	bodies := map[string][]byte{}
	for _, group := range specs.Groups {
		if _, there := loaded[group]; !there {
			return nil, fmt.Errorf("%s has no spec of %s", specDir, group)
		}
		if bodies[group], err = os.ReadFile(filepath.Join(specDir, group+".json")); err != nil { //nolint:gosec // The committed specs.
			return nil, err
		}
	}
	overrides, err := parseOverrides(committedOverrides)
	if err != nil {
		return nil, err
	}
	marks, err := parseMarks(committedMarks)
	if err != nil {
		return nil, err
	}
	return BuildWith(bodies, overrides, marks)
}

// Write makes dir hold files and nothing else. A file there that was not generated stops it before
// anything is touched.
func Write(dir string, files map[string][]byte) error {
	was, err := generatedFiles(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // Source code.
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := os.WriteFile(filepath.Join(dir, name), files[name], 0o644); err != nil { //nolint:gosec // Source code.
			return err
		}
	}
	for _, name := range was {
		if _, still := files[name]; !still {
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				return err
			}
		}
	}
	return nil
}

// systemFiles are what a file manager drops into a directory, as in package specs.
var systemFiles = []string{".DS_Store", "Thumbs.db", "desktop.ini"}

// systemFile reports one of them: it is neither refused nor touched.
func systemFile(e os.DirEntry) bool {
	return e.Type().IsRegular() && slices.Contains(systemFiles, e.Name())
}

// generatedFiles lists dir, which may be absent.
func generatedFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if systemFile(e) {
			continue
		}
		var content []byte
		if e.Type().IsRegular() {
			if content, err = os.ReadFile(filepath.Join(dir, e.Name())); err != nil { //nolint:gosec // As above.
				return nil, err
			}
		}
		if !bytes.HasPrefix(content, []byte(header)) {
			return nil, fmt.Errorf("%s holds %s, which was not generated: move it away", dir, e.Name())
		}
		names = append(names, e.Name())
	}
	return names, nil
}
