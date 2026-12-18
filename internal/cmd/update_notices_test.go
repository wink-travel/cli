package cmd

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	updater "github.com/wink-travel/cli/internal/update"
	"github.com/wink-travel/cli/internal/version"
)

// notified is a wink that looks for updates, with a newer release known and an older skill installed.
type notified struct {
	env     map[string]string
	info    version.Info
	tty     bool
	errTTY  bool
	ctx     context.Context
	lookups []string
}

func newNotified(t *testing.T) *notified {
	t.Helper()
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	installOlder(t, home, cwd)
	configDir := t.TempDir()
	mustMkdir(t, configDir, "update")
	if err := os.WriteFile(filepath.Join(configDir, "update", "release.json"), []byte(`{"version":"1.3.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	n := &notified{env: map[string]string{"HOME": home, "WINK_CONFIG_DIR": configDir},
		info: testInfo, tty: true, errTTY: true, ctx: context.Background()}
	previousAfter, previousStart := afterCommand, startLookup
	t.Cleanup(func() { afterCommand, startLookup = previousAfter, previousStart })
	afterCommand = showUpdateNotices
	startLookup = func(_, dir string) error {
		n.lookups = append(n.lookups, dir)
		return errors.New("a failure nobody should see")
	}
	return n
}

func (n *notified) run(args ...string) outcome {
	streams, stdout, stderr := testIO(n.tty)
	streams.ErrTTY = n.errTTY
	streams.Getenv = func(k string) string { return n.env[k] }
	code := ExecuteContext(n.ctx, n.info, args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

const upgradeNotice = "wink 1.3.0 is available (this is 1.2.3). To upgrade, "

func TestNoticesFollowTheCommandOnStderr(t *testing.T) {
	n := newNotified(t)
	got := n.run("version")
	lines := strings.Split(got.stderr, "\n")
	if got.code != 0 || len(lines) != 3 || !strings.HasPrefix(lines[0], upgradeNotice) || !strings.Contains(lines[1], "wink skills update") {
		t.Errorf("%d %q", got.code, got.stderr)
	}
	if got.stdout != testInfo.String()+"\n" {
		t.Errorf("stdout: %q", got.stdout)
	}
	if len(n.lookups) != 1 || n.lookups[0] != n.env["WINK_CONFIG_DIR"] {
		t.Errorf("lookups: %q", n.lookups)
	}
	if again := n.run("version"); again.stderr != "" || len(n.lookups) != 1 {
		t.Errorf("again: %q, %d lookups", again.stderr, len(n.lookups))
	}
}

func TestAFailedCommandKeepsItsErrorAndExitCode(t *testing.T) {
	n := newNotified(t)
	got := n.run("bogus")
	if got.code != 2 || !strings.HasPrefix(got.stderr, "Error: ") || !strings.Contains(got.stderr, upgradeNotice) {
		t.Errorf("%d %q", got.code, got.stderr)
	}
}

func TestUpdatesAreSuppressed(t *testing.T) {
	tests := map[string]struct {
		change func(*notified)
		args   []string
	}{
		"stdout is not a terminal": {change: func(n *notified) { n.tty = false }},
		"stderr is not a terminal": {change: func(n *notified) { n.errTTY = false }},
		"CI":                       {change: func(n *notified) { n.env["CI"] = "true" }},
		"WINK_NO_UPDATE_NOTIFIER":  {change: func(n *notified) { n.env["WINK_NO_UPDATE_NOTIFIER"] = "1" }},
		"development build":        {change: func(n *notified) { n.info.Version = "dev" }},
		"no place for the cache":   {change: func(n *notified) { maps.DeleteFunc(n.env, func(string, string) bool { return true }) }},
		"interrupted": {change: func(n *notified) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			n.ctx = ctx
		}},
		"json output": {args: []string{"version", "-o", "json"}},
		"yaml output": {args: []string{"version", "--output", "yaml"}},
		"jq filter":   {args: []string{"version", "--jq", "."}},
		"no config directory": {change: func(n *notified) {
			n.env["WINK_CONFIG_DIR"] = filepath.Join(n.env["WINK_CONFIG_DIR"], "missing")
		}},
		"dry run":    {args: []string{"api", "/api/x", "--dry-run", "--env", "staging"}},
		"completion": {args: []string{"__complete", "ver"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			n := newNotified(t)
			if tt.change != nil {
				tt.change(n)
			}
			args := tt.args
			if args == nil {
				args = []string{"version"}
			}
			got := n.run(args...)
			if strings.Contains(got.stderr+got.stdout, "1.3.0") || strings.Contains(got.stderr, "skills update") || len(n.lookups) != 0 {
				t.Errorf("%q, lookups %q", got.stderr, n.lookups)
			}
		})
	}
}

func TestNoConfigDirectoryIsCreated(t *testing.T) {
	n := newNotified(t)
	missing := filepath.Join(n.env["WINK_CONFIG_DIR"], "missing")
	n.env["WINK_CONFIG_DIR"] = missing
	n.run("version")
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("created %s: %v", missing, err)
	}
}

func TestSkillsThatUpdateWouldNotRefreshAreNotMentioned(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, n *notified, skill string){
		"edited": func(t *testing.T, _ *notified, skill string) {
			if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("mine"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"not installed": func(t *testing.T, _ *notified, skill string) {
			if err := os.RemoveAll(skill); err != nil {
				t.Fatal(err)
			}
		},
		"relative home": func(_ *testing.T, n *notified, _ string) { n.env["HOME"] = "relative" },
	} {
		n := newNotified(t)
		change(t, n, filepath.Join(n.env["HOME"], ".claude", "skills", "wink-cli"))
		if got := n.run("version"); !strings.Contains(got.stderr, upgradeNotice) || strings.Contains(got.stderr, "skills") {
			t.Errorf("%s: %q", name, got.stderr)
		}
	}
}

// The wink that is started in the background fills the cache that the next command reads.
func TestTheLookupFillsTheCache(t *testing.T) {
	n := newNotified(t)
	status := http.StatusOK
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"tag_name":"v1.4.0"}`))
	}))
	defer server.Close()
	previous := releaseURL
	defer func() { releaseURL = previous }()
	releaseURL = server.URL

	if got := n.run(updater.Argument); got != (outcome{}) {
		t.Errorf("%+v", got)
	}
	if got := n.run("version"); !strings.Contains(got.stderr, "wink 1.4.0 is available") {
		t.Errorf("%q", got.stderr)
	}
	status = http.StatusForbidden
	if got := n.run(updater.Argument); got != (outcome{code: 1}) {
		t.Errorf("failed: %+v", got)
	}
	status = http.StatusOK
	asked := requests.Load()
	for _, name := range []string{"CI", "WINK_NO_UPDATE_NOTIFIER"} {
		n.env[name] = "1"
		if got := n.run(updater.Argument); got != (outcome{code: 1}) || requests.Load() != asked {
			t.Errorf("%s: %+v, %d requests", name, got, requests.Load()-asked)
		}
		delete(n.env, name)
	}
}
