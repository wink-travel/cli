package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/fsutil"
)

func TestAllowed(t *testing.T) {
	tests := []struct {
		name, version string
		out, err      bool
		env           map[string]string
		want          bool
	}{
		{"a release on a terminal", "1.2.3", true, true, nil, true},
		{"stdout is piped", "1.2.3", false, true, nil, false},
		{"stderr is piped", "1.2.3", true, false, nil, false},
		{"CI", "1.2.3", true, true, map[string]string{"CI": "true"}, false},
		{"switched off", "1.2.3", true, true, map[string]string{"WINK_NO_UPDATE_NOTIFIER": "1"}, false},
		{"development build", "dev", true, true, nil, false},
		{"snapshot", "1.2.3-snapshot", true, true, nil, false},
		{"pseudo-version", "0.2.1-0.20261217070648-0026c96a1b2c", true, true, nil, false},
		{"changed checkout", "0.2.0+dirty", true, true, nil, false},
		{"no version", "", true, true, nil, false},
	}
	for _, tt := range tests {
		if got := Allowed(tt.version, tt.out, tt.err, func(k string) string { return tt.env[k] }); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestNewer(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"1.2.4", "1.2.3", true}, {"1.10.0", "1.9.9", true}, {"2.0.0", "1.9.9", true},
		{"1.2.3", "1.2.3", false}, {"1.2.3", "1.3.0", false}, {"0.9.9", "1.0.0", false},
		{"", "1.2.3", false}, {"1.2.3", "dev", false},
	}
	for _, tt := range tests {
		if got := newer(tt.a, tt.b); got != tt.want {
			t.Errorf("newer(%q, %q) = %v", tt.a, tt.b, got)
		}
	}
}

var noon = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

// world is a Notifier and what it did.
type world struct {
	Notifier
	lookups, skillChecks int
	outdated             bool
}

func newWorld(t *testing.T) *world {
	w := &world{}
	w.Notifier = Notifier{
		Dir: filepath.Join(t.TempDir(), "wink", "update"), Version: "1.2.3", Now: noon,
		StartLookup:    func() error { w.lookups++; return nil },
		SkillsOutdated: func() bool { w.skillChecks++; return w.outdated },
		Upgrade:        func() string { return "do this" },
	}
	return w
}

func (w *world) put(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(w.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.Dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (w *world) expect(t *testing.T, when string, lookups, skillChecks int, lines ...string) {
	t.Helper()
	if got := w.Notices(context.Background()); !slices.Equal(got, lines) {
		t.Errorf("%s: printed %q, want %q", when, got, lines)
	}
	if w.lookups != lookups || w.skillChecks != skillChecks {
		t.Errorf("%s: %d lookups and %d skill checks, want %d and %d", when, w.lookups, w.skillChecks, lookups, skillChecks)
	}
}

const upgradeLine = "wink 1.3.0 is available (this is 1.2.3). To upgrade, do this"

func TestEverythingHappensOnceADay(t *testing.T) {
	w := newWorld(t)
	w.outdated = true
	w.expect(t, "first command", 1, 1, skillsNotice)
	w.expect(t, "same moment", 1, 1)
	w.put(t, releaseFile, `{"version":"1.3.0"}`)
	w.expect(t, "answer is in", 1, 1, upgradeLine)
	w.Now = noon.Add(interval - time.Second)
	w.expect(t, "a second early", 1, 1)
	w.Now = noon.Add(interval)
	w.expect(t, "a day later", 2, 2, upgradeLine, skillsNotice)
}

func TestNoNoticeWithoutANewerRelease(t *testing.T) {
	for _, content := range []string{`{"version":"1.2.3"}`, `{"version":"1.2.2"}`, `{"version":"9.9.9\u001b[2J"}`, `{"version":"v2.0.0"}`, `{`, ``} {
		w := newWorld(t)
		w.put(t, releaseFile, content)
		w.expect(t, content, 1, 1)
	}
}

func TestSkillsAreCheckedAgainByAnotherVersion(t *testing.T) {
	w := newWorld(t)
	w.expect(t, "first", 1, 1)
	w.Version, w.outdated = "1.3.0", true
	w.expect(t, "upgraded", 1, 2, skillsNotice)
}

func TestAFailedLookupIsNotTriedAgainTheSameDay(t *testing.T) {
	w := newWorld(t)
	w.StartLookup = func() error { w.lookups++; return errors.New("no") }
	w.expect(t, "first", 1, 1)
	w.expect(t, "second", 1, 1)
}

func TestAFailedLookupIsTriedAgainAfterAnHour(t *testing.T) {
	w := newWorld(t)
	w.expect(t, "first", 1, 1)
	RecordFailure(w.Dir, noon)
	w.Now = noon.Add(retryInterval - time.Second)
	w.expect(t, "a second early", 1, 1)
	w.Now = noon.Add(retryInterval)
	w.expect(t, "an hour later", 2, 1)
	w.Now = noon.Add(retryInterval + interval - time.Second)
	w.expect(t, "a lookup that did not fail waits the day", 2, 2)
}

func TestADamagedStateAndAWrongClockHeal(t *testing.T) {
	for _, content := range []string{`{`, `{"lookedUpAt":"2099-01-01T00:00:00Z","skillsCheckedAt":"2099-01-01T00:00:00Z","skillsCheckedBy":"1.2.3"}`} {
		w := newWorld(t)
		w.put(t, stateFile, content)
		w.expect(t, content, 1, 1)
		w.expect(t, content+" again", 1, 1)
	}
}

// What cannot be recorded would happen after every command.
func TestNothingIsDoneWhereNothingCanBeRecorded(t *testing.T) {
	w := newWorld(t)
	w.outdated = true
	if err := os.WriteFile(filepath.Dir(filepath.Dir(w.Dir))+"/file", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	w.Dir = filepath.Join(filepath.Dir(filepath.Dir(w.Dir)), "file", "update")
	w.expect(t, "the directory cannot be made", 0, 0)

	w = newWorld(t)
	w.put(t, "other", "")
	if err := os.Mkdir(filepath.Join(w.Dir, stateFile), 0o700); err != nil {
		t.Fatal(err)
	}
	w.expect(t, "the state cannot be read", 0, 0)

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return
	}
	w = newWorld(t)
	w.put(t, "other", "")
	if err := os.Chmod(w.Dir, 0o500); err != nil { //nolint:gosec // a directory needs the x bit
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(w.Dir, 0o700) }) //nolint:gosec // a directory needs the x bit
	w.expect(t, "the directory is read-only", 0, 0)
}

func TestABusyStateIsNotWaitedFor(t *testing.T) {
	w := newWorld(t)
	w.put(t, "other", "")
	unlock, err := fsutil.Lock(context.Background(), filepath.Join(w.Dir, lockFile), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	w.expect(t, "locked", 0, 0)
	if took := time.Since(started); took > time.Second {
		t.Errorf("waited %s", took)
	}
	unlock()
	w.expect(t, "free", 1, 1)
}

func TestFilesArePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no permission bits")
	}
	w := newWorld(t)
	w.expect(t, "first", 1, 1)
	for path, want := range map[string]os.FileMode{w.Dir: 0o700, filepath.Join(w.Dir, stateFile): 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, %v", path, info, err)
		}
	}
	if content, err := os.ReadFile(filepath.Join(w.Dir, stateFile)); err != nil || !strings.Contains(string(content), `"skillsCheckedBy":"1.2.3"`) {
		t.Errorf("%s, %v", content, err)
	}
}
