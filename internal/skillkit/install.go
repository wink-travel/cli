package skillkit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Install results.
const (
	ResultWritten   = "written"
	ResultUnchanged = "unchanged"
	ResultRefused   = "refused"
	ResultFailed    = "failed"
)

// Outcome reports what Install did at Dest.
type Outcome struct {
	Dest   string
	Result string // ResultWritten, ResultUnchanged or ResultRefused (ResultFailed is set by callers)
	Reason string // set when refused
}

// rename is os.Rename; tests replace it to inject failures.
var rename = os.Rename

// Install writes skill s to dest unless that would clobber local edits. A
// modified install is replaced only with force, and a symlink or non-directory
// at dest is never replaced. The error is for I/O failure, including a failure to inspect dest.
func Install(dest string, s Skill, cliVersion string, force bool) (Outcome, error) {
	st, err := Inspect(dest, s)
	if err != nil {
		return Outcome{}, err
	}
	switch st {
	case StateCurrent:
		return Outcome{Dest: dest, Result: ResultUnchanged}, nil
	case StateModified:
		if !isRealDir(dest) {
			return refused(dest, notADirReason(dest)), nil
		}
		if !force && InstalledByNewerWink(dest, s) {
			return refused(dest, fmt.Sprintf("%s was installed by a newer wink; upgrade wink to manage it", dest)), nil
		}
		if !force {
			return refused(dest, fmt.Sprintf("%s has local changes or was not installed by wink; use --force to replace it", dest)), nil
		}
	}
	if err := writeAtomically(dest, s, cliVersion); err != nil {
		return Outcome{}, err
	}
	return Outcome{Dest: dest, Result: ResultWritten}, nil
}

func refused(dest, reason string) Outcome {
	return Outcome{Dest: dest, Result: ResultRefused, Reason: reason}
}

// notADirReason says what is at dest instead of a directory, for the refusal to replace it.
func notADirReason(dest string) string {
	if info, err := os.Lstat(dest); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Sprintf("%s is a symlink; wink does not replace symlinks (--force does not either), remove it first", dest)
	}
	return fmt.Sprintf("%s is a file, not a directory; remove it first", dest)
}

func isRealDir(p string) bool {
	info, err := os.Lstat(p)
	return err == nil && info.IsDir()
}

// writeAtomically stages the skill beside dest and swaps it in, restoring the
// previous directory if anything fails.
func writeAtomically(dest string, s Skill, cliVersion string) error {
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil { //nolint:gosec // skills are shared, readable directories
		return fmt.Errorf("create %s: %w", parent, err)
	}
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(dest)+".tmp-")
	if err != nil {
		return fmt.Errorf("stage %s: %w", dest, err)
	}
	if err := stage(tmp, s, cliVersion); err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	return swap(dest, tmp)
}

func stage(dir string, s Skill, cliVersion string) error {
	if err := os.Chmod(dir, 0o755); err != nil { //nolint:gosec // skill files are meant to be readable
		return fmt.Errorf("stage %s: %w", dir, err)
	}
	for _, f := range s.Files {
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(f.Path)), f.Data); err != nil {
			return err
		}
	}
	m := Manifest{Schema: manifestSchema, Name: s.Name, SkillVersion: s.Version, CLIVersion: cliVersion, Files: s.Hashes()}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	return writeFile(filepath.Join(dir, ManifestFile), append(data, '\n'))
}

func writeFile(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { //nolint:gosec // skills are shared, readable directories
		return fmt.Errorf("create %s: %w", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil { //nolint:gosec // skill files are meant to be readable
		return fmt.Errorf("write %s: %w", p, err)
	}
	return nil
}

// swap moves tmp into place at dest; the old directory is kept aside until the new one is in.
func swap(dest, tmp string) error {
	old := ""
	if _, err := os.Lstat(dest); err == nil {
		old = tmp + ".old"
		if err := rename(dest, old); err != nil {
			_ = os.RemoveAll(tmp)
			return fmt.Errorf("move %s aside: %w", dest, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("inspect %s: %w", dest, err)
	}
	if err := rename(tmp, dest); err != nil {
		_ = os.RemoveAll(tmp)
		if old != "" {
			if rerr := rename(old, dest); rerr != nil {
				return fmt.Errorf("install %s: %w (restoring the old copy also failed: %w; it is at %s)", dest, err, rerr, old)
			}
		}
		return fmt.Errorf("install %s: %w", dest, err)
	}
	if old != "" {
		_ = os.RemoveAll(old) // best effort: the new install is already in place
	}
	return nil
}
