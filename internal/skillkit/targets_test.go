package skillkit

import (
	"os"
	"path/filepath"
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
		{"codex", "user", filepath.Join(home, ".codex", "skills")},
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

func TestTargetsCodexHomeOverride(t *testing.T) {
	home, ch := t.TempDir(), t.TempDir()
	g, err := Targets(Env{Home: home, CodexHome: ch}, "codex", "user")
	if err != nil || g[0].Root != filepath.Join(ch, "skills") {
		t.Fatalf("%v %v", g, err)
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
	// CodexHome existence counts
	ch := t.TempDir()
	g, err = Targets(Env{Home: home, CodexHome: ch}, "all", "user")
	if err != nil || len(g) != 2 {
		t.Fatalf("codexhome: %v %v", g, err)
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
