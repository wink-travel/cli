package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// maxLinks is how many symlinks one path may go through.
const maxLinks = 40

// writeTarget returns the real file behind path, so that a symlinked config file survives the
// rename. It follows links the way the system does when reading: one name at a time, so that ".."
// after a link goes up from where the link points. The file itself, and the directories after the
// last link, need not exist yet.
func writeTarget(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, names := fromRoot(absolute, "")
	links, missing := 0, false
	for len(names) > 0 {
		name := names[0]
		names = names[1:]
		if name == ".." {
			if missing {
				return "", errors.New("a link goes up from a directory that does not exist")
			}
			resolved = filepath.Dir(resolved)
			continue
		}
		next := filepath.Join(resolved, name)
		info, err := os.Lstat(next)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			resolved, missing = next, true
		case err != nil:
			return "", err
		case info.Mode()&fs.ModeSymlink == 0:
			resolved = next
		default:
			if links++; links > maxLinks {
				return "", errors.New("too many levels of symbolic links")
			}
			target, err := os.Readlink(next)
			if err != nil {
				return "", err
			}
			var rest []string
			resolved, rest = fromRoot(target, resolved)
			names = slices.Concat(rest, names)
		}
	}
	return resolved, nil
}

// fromRoot splits path into the directory to start from and the names to follow from there. A
// relative path starts from dir, and one that starts at a root without naming a volume, as Windows
// allows, takes the volume of dir.
func fromRoot(path, dir string) (string, []string) {
	volume := filepath.VolumeName(path)
	rest := path[len(volume):]
	if rest != "" && os.IsPathSeparator(rest[0]) {
		if volume == "" {
			volume = filepath.VolumeName(dir)
		}
		dir = volume + string(filepath.Separator)
	}
	names := strings.Split(filepath.ToSlash(rest), "/")
	return dir, slices.DeleteFunc(names, func(name string) bool { return name == "" || name == "." })
}

// sameAsRead refuses to write anywhere but the file that was read, whatever the system makes of the
// links on the way to it.
func sameAsRead(path, target string) error {
	read, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	write, err := os.Stat(target)
	if err != nil || !os.SameFile(read, write) {
		return errors.New("cannot tell which file its links lead to")
	}
	return nil
}
