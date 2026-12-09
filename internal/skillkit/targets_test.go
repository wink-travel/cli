package skillkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
}

func TestTargetsPaths(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mkdir(t, filepath.Join(cwd, ".git"))
	env := Env{Home: home, Cwd: cwd}
	got := AllTargets(env)
	want := []Target{
		{"claude", "user", filepath.Join(home, ".claude", "skills")},
		{"codex", "user", filepath.Join(home, ".agents", "skills")},
		{"claude", "project", filepath.Join(cwd, ".claude", "skills")},
		{"codex", "project", filepath.Join(cwd, ".agents", "skills")},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] got %v want %v", i, got[i], want[i])
		}
	}
	for _, w := range want {
		g, err := Targets(env, w.Client, w.Scope)
		if err != nil || len(g) != 1 || g[0] != w {
			t.Errorf("Targets(%s,%s)=%v,%v", w.Client, w.Scope, g, err)
		}
	}
}

func TestProjectRoot(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	mkdir(t, sub)
	if got := ProjectRoot(sub); got != sub {
		t.Errorf("none: got %s", got)
	}
	mkdir(t, filepath.Join(root, ".git"))
	if got := ProjectRoot(sub); got != root {
		t.Errorf("dir: got %s", got)
	}
	wt := t.TempDir()
	mkdir(t, filepath.Join(wt, "x"))
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: /elsewhere"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	if got := ProjectRoot(filepath.Join(wt, "x")); got != wt {
		t.Errorf("file: got %s", got)
	}
}

func TestTargetsAllSkipsMissingClientHome(t *testing.T) {
	home := t.TempDir()
	mkdir(t, filepath.Join(home, ".claude"))
	g, err := Targets(Env{Home: home}, "all", "user")
	if err != nil || len(g) != 1 || g[0].Client != "claude" {
		t.Fatalf("%v %v", g, err)
	}
	// explicit client is never dropped
	g, err = Targets(Env{Home: home}, "codex", "user")
	if err != nil || len(g) != 1 || g[0].Client != "codex" {
		t.Fatalf("explicit: %v %v", g, err)
	}
	// ~/.agents alone does not mark Codex as installed; ~/.codex does
	mkdir(t, filepath.Join(home, ".agents"))
	if g, err = Targets(Env{Home: home}, "all", "user"); err != nil || len(g) != 1 {
		t.Fatalf("agents only: %v %v", g, err)
	}
	mkdir(t, filepath.Join(home, ".codex"))
	g, err = Targets(Env{Home: home}, "all", "user")
	if err != nil || len(g) != 2 || g[1].Root != filepath.Join(home, ".agents", "skills") {
		t.Fatalf("codex marker: %v %v", g, err)
	}
}

func TestTargetsAllNoneLeft(t *testing.T) {
	if _, err := Targets(Env{Home: t.TempDir()}, "all", "user"); err == nil {
		t.Fatal("want error")
	}
}

func TestTargetsProjectNeverDrops(t *testing.T) {
	cwd := t.TempDir()
	g, err := Targets(Env{Home: t.TempDir(), Cwd: cwd}, "all", "project")
	if err != nil || len(g) != 2 {
		t.Fatalf("%v %v", g, err)
	}
}

func TestTargetsErrors(t *testing.T) {
	env := Env{Home: t.TempDir(), Cwd: t.TempDir()}
	if _, err := Targets(Env{Cwd: env.Cwd}, "claude", "user"); err == nil {
		t.Error("empty home: want error")
	}
	if _, err := Targets(env, "cursor", "user"); err == nil {
		t.Error("bad client")
	}
	if _, err := Targets(env, "claude", "global"); err == nil {
		t.Error("bad scope")
	}
}

func TestTargetsDeduplicateWhenTheProjectRootIsHome(t *testing.T) {
	home := t.TempDir()
	mkdir(t, filepath.Join(home, ".claude"))
	mkdir(t, filepath.Join(home, ".codex"))
	env := Env{Home: home, Cwd: home}
	got := AllTargets(env)
	want := []Target{
		{"claude", "user", filepath.Join(home, ".claude", "skills")},
		{"codex", "user", filepath.Join(home, ".agents", "skills")},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("AllTargets: got %v want %v", got, want)
	}
	if g, err := Targets(env, "all", "user"); err != nil || len(g) != 2 {
		t.Errorf("user scope: %v %v", g, err)
	}
	// a .git at home puts the project root at home from any subdirectory
	mkdir(t, filepath.Join(home, ".git"))
	mkdir(t, filepath.Join(home, "sub"))
	if got := AllTargets(Env{Home: home, Cwd: filepath.Join(home, "sub")}); len(got) != 2 {
		t.Errorf("dotfiles repo: got %v", got)
	}
}

func TestTargetsRefuseProjectScopeAtHome(t *testing.T) {
	home := t.TempDir()
	_, err := Targets(Env{Home: home, Cwd: home}, "claude", "project")
	if err == nil || !strings.Contains(err.Error(), "home directory") || !strings.Contains(err.Error(), "inside a project") {
		t.Errorf("err = %v", err)
	}
	if !ProjectIsHome(Env{Home: home, Cwd: home + "/"}) || ProjectIsHome(Env{Home: home, Cwd: t.TempDir()}) || ProjectIsHome(Env{Cwd: home}) {
		t.Error("ProjectIsHome")
	}
}
