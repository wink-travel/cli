package cmd

import (
	"fmt"
	"os"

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
	return skillkit.Env{Home: home, CodexHome: s.streams.Getenv("CODEX_HOME"), Cwd: cwd}, nil
}
