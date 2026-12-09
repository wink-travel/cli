package skillkit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const skillFile = "SKILL.md"

// File is one file of a skill; Path is slash-separated and relative to the skill directory.
type File struct {
	Path string
	Data []byte
}

// Skill is a bundled agent skill.
type Skill struct {
	Name        string
	Version     string
	Description string
	// Files are sorted by Path.
	Files []File
}

// Bundled reads every top-level directory of fsys that holds a SKILL.md and validates its frontmatter.
func Bundled(fsys fs.FS) ([]Skill, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read skills: %w", err)
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := fs.Stat(fsys, path.Join(e.Name(), skillFile)); err != nil {
			continue
		}
		s, err := readSkill(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func readSkill(fsys fs.FS, dir string) (Skill, error) {
	md, err := fs.ReadFile(fsys, path.Join(dir, skillFile))
	if err != nil {
		return Skill{}, fmt.Errorf("skill %s: %w", dir, err)
	}
	fm, err := ParseFrontmatter(md)
	if err != nil {
		return Skill{}, fmt.Errorf("skill %s: %w", dir, err)
	}
	if errs := ValidateFrontmatter(fm, dir); len(errs) > 0 {
		msgs := make([]string, len(errs))
		for i, e := range errs {
			msgs[i] = e.Error()
		}
		return Skill{}, fmt.Errorf("skill %s: invalid frontmatter: %s", dir, strings.Join(msgs, "; "))
	}
	var files []File
	err = fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		files = append(files, File{Path: strings.TrimPrefix(p, dir+"/"), Data: data})
		return nil
	})
	if err != nil {
		return Skill{}, fmt.Errorf("skill %s: %w", dir, err)
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return Skill{Name: fm.Name, Version: fm.Version, Description: fm.Description, Files: files}, nil
}

// Hashes maps each file path to the hex sha256 of its content.
func (s Skill) Hashes() map[string]string {
	h := make(map[string]string, len(s.Files))
	for _, f := range s.Files {
		sum := sha256.Sum256(f.Data)
		h[f.Path] = hex.EncodeToString(sum[:])
	}
	return h
}
