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
	// A relative path is walked from ".": making it absolute would go by the name of the working
	// directory, which may itself be reached through a link.
	resolved, names := fromRoot(path, ".")
	links, missing := 0, false
	for len(names) > 0 {
		name := names[0]
		names = names[1:]
		if name == ".." {
			if missing {
				return "", errors.New("a link goes up from a directory that does not exist")
			}
			resolved = up(resolved)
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
			if len(names) == 0 && namesADirectory(target) {
				return "", errors.New("it links to a directory, not a file")
			}
			var rest []string
			resolved, rest = fromRoot(target, resolved)
			names = slices.Concat(rest, names)
		}
	}
	return resolved, nil
}

// up returns the parent of a directory that holds no links. Above ".", only ".." can say it.
func up(dir string) string {
	if dir[len(filepath.VolumeName(dir)):] == "." || filepath.Base(dir) == ".." {
		return filepath.Join(dir, "..")
	}
	return filepath.Dir(dir)
}

func namesADirectory(target string) bool {
	slashed := filepath.ToSlash(target)
	return strings.HasSuffix(slashed, "/") || strings.HasSuffix(slashed, "/.")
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
	if volume != "" && (rest == "" || !os.IsPathSeparator(rest[0])) {
		// A drive with no root, as in "D:cfg", is the current directory of that drive. Any other
		// volume, such as a bare "\\server\share", is a root by itself.
		if len(volume) == 2 && volume[1] == ':' {
			dir = volume + "."
		} else {
			dir = volume + string(filepath.Separator)
		}
	}
	names := strings.Split(filepath.ToSlash(rest), "/")
	return dir, slices.DeleteFunc(names, func(name string) bool { return name == "" || name == "." })
}

// sameAsRead refuses to write anywhere but the file that was read, whatever the system makes of the
// links on the way to it.
func sameAsRead(path, target string) error {
	unsure := errors.New("cannot tell which file its links lead to")
	read, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		// Nothing was read, so there must be nothing to replace.
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
			return unsure
		}
		return nil
	}
	if err != nil {
		return err
	}
	if write, err := os.Stat(target); err != nil || !os.SameFile(read, write) {
		return unsure
	}
	return nil
}
