package skillkit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Env carries the environment inputs that decide where skills live.
type Env struct {
	Home      string // user home directory
	CodexHome string // $CODEX_HOME; empty means the default ~/.codex
	Cwd       string // working directory
}

// Target is one place a skill can be installed.
type Target struct {
	Client string // claude | codex
	Scope  string // user | project
	Root   string // directory that holds the skill directories
}

const (
	clientClaude = "claude"
	clientCodex  = "codex"
	clientAll    = "all"
	scopeUser    = "user"
	scopeProject = "project"
)

// ProjectRoot returns the nearest ancestor of cwd holding a .git (directory
// or file), or cwd itself when there is none.
func ProjectRoot(cwd string) string {
	for dir := cwd; ; {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return cwd
		}
		dir = parent
	}
}

func (e Env) codexHome() string {
	if e.CodexHome != "" {
		return e.CodexHome
	}
	return filepath.Join(e.Home, ".codex")
}

func (e Env) clientHome(client string) string {
	if client == clientClaude {
		return filepath.Join(e.Home, ".claude")
	}
	return e.codexHome()
}

func (e Env) root(client, scope string) string {
	switch {
	case client == clientClaude && scope == scopeUser:
		return filepath.Join(e.Home, ".claude", "skills")
	case client == clientCodex && scope == scopeUser:
		return filepath.Join(e.codexHome(), "skills")
	case client == clientClaude:
		return filepath.Join(ProjectRoot(e.Cwd), ".claude", "skills")
	default:
		return filepath.Join(ProjectRoot(e.Cwd), ".agents", "skills")
	}
}

// AllTargets returns the four client/scope destinations.
func AllTargets(env Env) []Target {
	var out []Target
	for _, scope := range []string{scopeUser, scopeProject} {
		for _, client := range []string{clientClaude, clientCodex} {
			out = append(out, Target{client, scope, env.root(client, scope)})
		}
	}
	return out
}

// Targets resolves the destinations for a client (claude|codex|all) and scope
// (user|project). At user scope, client "all" skips clients whose home
// directory does not exist.
func Targets(env Env, client, scope string) ([]Target, error) {
	var clients []string
	switch client {
	case clientClaude, clientCodex:
		clients = []string{client}
	case clientAll:
		clients = []string{clientClaude, clientCodex}
	default:
		return nil, fmt.Errorf("unknown client %q (want claude, codex or all)", client)
	}
	if scope != scopeUser && scope != scopeProject {
		return nil, fmt.Errorf("unknown scope %q (want user or project)", scope)
	}
	if scope == scopeUser && env.Home == "" {
		return nil, errors.New("HOME is not set; cannot resolve user-scope skill directories")
	}
	var out []Target
	for _, c := range clients {
		if scope == scopeUser && client == clientAll {
			if info, err := os.Stat(env.clientHome(c)); err != nil || !info.IsDir() {
				continue
			}
		}
		out = append(out, Target{c, scope, env.root(c, scope)})
	}
	if len(out) == 0 {
		return nil, errors.New("no agent client directory found (~/.claude, ~/.codex); pass --client claude or --client codex")
	}
	return out, nil
}
