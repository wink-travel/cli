package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// ReadFile reads a file that another wink process may be replacing.
func ReadFile(path string) (content []byte, err error) {
	err = whileBusy(runtime.GOOS, busyTimeout, func() (err error) {
		content, err = os.ReadFile(path) //nolint:gosec // callers name their own files
		return err
	})
	return content, err
}

// ReplaceFile writes a private temporary file beside path and renames it over path, so that a reader
// sees either the old content or the new.
func ReplaceFile(path string, content []byte) (err error) {
	// CreateTemp creates the file with mode 0600.
	temp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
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
	return whileBusy(runtime.GOOS, busyTimeout, func() error { return os.Rename(temp.Name(), path) })
}
