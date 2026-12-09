package skillkit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Env carries the environment inputs that decide where skills live.
type Env struct {
	Home string // user home directory
	Cwd  string // working directory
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

// clientHome is the directory whose existence shows that a client is installed
// (used to skip clients at user scope with --client all). For Codex it is
// ~/.codex, Codex's own state directory (config.toml), not the install root:
// skills go to ~/.agents/skills (OpenAI's documented user location; CODEX_HOME
// plays no part in skill discovery), and ~/.agents may be shared with other
// tools and exist without Codex.
func (e Env) clientHome(client string) string {
	if client == clientClaude {
		return filepath.Join(e.Home, ".claude")
	}
	return filepath.Join(e.Home, ".codex")
}

func (e Env) root(client, scope string) string {
	switch {
	case client == clientClaude && scope == scopeUser:
		return filepath.Join(e.Home, ".claude", "skills")
	case client == clientCodex && scope == scopeUser:
		return filepath.Join(e.Home, ".agents", "skills")
	case client == clientClaude:
		return filepath.Join(ProjectRoot(e.Cwd), ".claude", "skills")
	default:
		return filepath.Join(ProjectRoot(e.Cwd), ".agents", "skills")
	}
}

// ProjectIsHome reports whether project scope would resolve to the home directory itself, which is
// where user scope lives: cwd is $HOME, or $HOME is a git repository (dotfiles) holding cwd.
func ProjectIsHome(env Env) bool {
	return env.Home != "" && env.Cwd != "" && filepath.Clean(ProjectRoot(env.Cwd)) == filepath.Clean(env.Home)
}

// ErrProjectIsHome is returned when project scope is asked for but the project root is the home directory.
var ErrProjectIsHome = errors.New("the project directory is the home directory, where user scope already installs; run this from inside a project")

// dedupe keeps the first target for each cleaned Root, so a destination is never reported or written twice.
func dedupe(in []Target) []Target {
	seen := map[string]bool{}
	var out []Target
	for _, t := range in {
		root := filepath.Clean(t.Root)
		if seen[root] {
			continue
		}
		seen[root] = true
		out = append(out, t)
	}
	return out
}

// AllTargets returns the client/scope destinations, user scope before project scope. A project
// scope destination that is the same directory as a user scope one (project root equals home) is
// left out, so the entry reports scope user.
func AllTargets(env Env) []Target {
	var out []Target
	for _, scope := range []string{scopeUser, scopeProject} {
		for _, client := range []string{clientClaude, clientCodex} {
			out = append(out, Target{client, scope, env.root(client, scope)})
		}
	}
	return dedupe(out)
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
	if scope == scopeProject && ProjectIsHome(env) {
		return nil, ErrProjectIsHome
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
	out = dedupe(out)
	if len(out) == 0 {
		return nil, errors.New("no agent client directory found (~/.claude, ~/.codex); pass --client claude or --client codex")
	}
	return out, nil
}
