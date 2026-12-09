package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/skillkit"
)

// skillEnv gathers what decides where skills are installed. Cwd is always absolute; Home may be empty,
// which skillkit.Targets refuses for user scope.
func skillEnv(s *session) (skillkit.Env, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return skillkit.Env{}, fmt.Errorf("find the working directory: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = s.streams.Getenv("HOME")
	}
	codexHome := s.streams.Getenv("CODEX_HOME")
	if codexHome != "" && !filepath.IsAbs(codexHome) {
		return skillkit.Env{}, clierr.Usagef("CODEX_HOME must be an absolute path, got %q", codexHome)
	}
	return skillkit.Env{Home: home, CodexHome: codexHome, Cwd: cwd}, nil
}
