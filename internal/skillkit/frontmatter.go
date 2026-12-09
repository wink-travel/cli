// Package skillkit reads, validates and installs the agent skills bundled in the CLI.
package skillkit

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

const (
	maxNameLen          = 64
	maxDescriptionLen   = 1024
	maxCompatibilityLen = 500
	requiredLicense     = "Apache-2.0"
)

var (
	frontmatterStart = []byte("---\n")
	frontmatterEnd   = []byte("\n---\n")
	namePattern      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	// allowedKeys are the top-level keys a SKILL.md may carry.
	allowedKeys = []string{
		"name", "description", "license", "compatibility", "metadata", "allowed-tools",
		"argument-hint", "disable-model-invocation", "user-invocable", "model", "effort",
		"context", "agent", "hooks",
	}
)

// Frontmatter is the YAML header of a SKILL.md.
type Frontmatter struct {
	Name          string
	Description   string
	License       string
	Compatibility string
	// Version is metadata.version.
	Version string
	// Keys are the top-level keys in document order.
	Keys []string
}

type rawFrontmatter struct {
	Name          string `yaml:"name"`
	Description   string `yaml:"description"`
	License       string `yaml:"license"`
	Compatibility string `yaml:"compatibility"`
	Metadata      struct {
		Version string `yaml:"version"`
	} `yaml:"metadata"`
}

// ParseFrontmatter reads the YAML between the leading "---" line and the next "---" line.
func ParseFrontmatter(md []byte) (Frontmatter, error) {
	if !bytes.HasPrefix(md, frontmatterStart) {
		return Frontmatter{}, errors.New("frontmatter: document must start with a --- line")
	}
	rest := md[len(frontmatterStart)-1:] // keep the newline so an empty block still finds "\n---\n"
	end := bytes.Index(rest, frontmatterEnd)
	if end < 0 {
		return Frontmatter{}, errors.New("frontmatter: closing --- line not found")
	}
	block := rest[:end]

	var root yaml.Node
	if err := yaml.Unmarshal(block, &root); err != nil {
		return Frontmatter{}, fmt.Errorf("frontmatter: invalid YAML: %w", err)
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return Frontmatter{}, errors.New("frontmatter: must be a YAML mapping")
	}
	mapping := root.Content[0]

	var raw rawFrontmatter
	if err := mapping.Decode(&raw); err != nil {
		return Frontmatter{}, fmt.Errorf("frontmatter: invalid field type: %w", err)
	}

	keys := make([]string, 0, len(mapping.Content)/2)
	for i := 0; i < len(mapping.Content); i += 2 {
		keys = append(keys, mapping.Content[i].Value)
	}
	return Frontmatter{
		Name: raw.Name, Description: raw.Description, License: raw.License,
		Compatibility: raw.Compatibility, Version: raw.Metadata.Version, Keys: keys,
	}, nil
}

// ValidateFrontmatter returns one error per broken rule; folder is the skill's directory name.
func ValidateFrontmatter(f Frontmatter, folder string) []error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if f.Name != folder {
		add("name must equal the folder name %q, got %q", folder, f.Name)
	}
	if !namePattern.MatchString(f.Name) {
		add("name must match %s, got %q", namePattern, f.Name)
	}
	if n := utf8.RuneCountInString(f.Name); n > maxNameLen {
		add("name must be at most %d characters, got %d", maxNameLen, n)
	}
	if f.Description == "" {
		add("description must not be empty")
	}
	if n := utf8.RuneCountInString(f.Description); n > maxDescriptionLen {
		add("description must be at most %d characters, got %d", maxDescriptionLen, n)
	}
	if f.License != requiredLicense {
		add("license must be %s, got %q", requiredLicense, f.License)
	}
	if n := utf8.RuneCountInString(f.Compatibility); n > maxCompatibilityLen {
		add("compatibility must be at most %d characters, got %d", maxCompatibilityLen, n)
	}
	if f.Version == "" {
		add("metadata.version is required")
	}
	for _, k := range f.Keys {
		if !slices.Contains(allowedKeys, k) {
			add("unknown key %s", k)
		}
	}
	return errs
}
