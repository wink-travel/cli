// Package update tells the user about a newer wink, or newer agent skills, without getting in the
// way: no command ever waits for the network, and whatever goes wrong is left unsaid.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/fsutil"
)

const (
	// interval is the least time between two lookups, and between two showings of one notice.
	interval = 24 * time.Hour

	// retryInterval is the least time before a lookup that failed is tried again.
	retryInterval = time.Hour

	// stateFile is written by the command the user runs, and releaseFile by the lookup, so that
	// neither can undo what the other wrote.
	stateFile   = "state.json"
	releaseFile = "release.json"
	lockFile    = "state.lock"

	skillsNotice = "The installed Wink agent skills are older than this wink. To refresh them, run: wink skills update"
)

// releaseVersion is the version of a release. Snapshots, pseudo-versions and "dev" do not match, and
// neither does anything that would be unsafe to print.
var releaseVersion = regexp.MustCompile(`^[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}$`)

// Allowed reports whether a wink of this version may look for updates and speak of them here.
func Allowed(version string, outTTY, errTTY bool, getenv func(string) string) bool {
	return outTTY && errTTY && !SwitchedOff(getenv) && releaseVersion.MatchString(version)
}

// SwitchedOff reports whether the environment asks for no lookups and no notices.
func SwitchedOff(getenv func(string) string) bool {
	return getenv("CI") != "" || getenv("WINK_NO_UPDATE_NOTIFIER") != ""
}

// Notifier decides what is due after a command.
type Notifier struct {
	// Dir is where the answers and times are kept. It need not exist.
	Dir string
	// Version is the running wink.
	Version string
	Now     time.Time
	// StartLookup starts a lookup of the latest release and does not wait for it.
	StartLookup func() error
	// SkillsOutdated reports whether installed skills are older than the bundled ones.
	SkillsOutdated func() bool
	// Upgrade says how to upgrade this wink.
	Upgrade func() string
}

// state is when each thing was last done.
type state struct {
	LookedUpAt      time.Time `json:"lookedUpAt"`
	AnnouncedAt     time.Time `json:"announcedAt"`
	SkillsCheckedAt time.Time `json:"skillsCheckedAt"`
	// SkillsCheckedBy is the version that checked: another one bundles other skills.
	SkillsCheckedBy string `json:"skillsCheckedBy"`
}

type release struct {
	Version string `json:"version"`
}

// duties is what to do after this command.
type duties struct{ lookUp, announce, checkSkills bool }

// Notices returns the lines to show now, most often none, and starts a lookup when one is due.
// Everything is recorded before it is done: where nothing can be recorded nothing is done either,
// or it would be done after every command.
func (n Notifier) Notices(ctx context.Context) []string {
	latest := n.latest()
	todo := n.claim(ctx, latest)
	if todo == (duties{}) {
		return nil
	}
	// The lock is let go by now: the skills check reads the disk, and other winks need not wait for it.
	var lines []string
	if todo.lookUp {
		// One that does not start is tried again when the next is due.
		_ = n.StartLookup()
	}
	if todo.announce {
		lines = append(lines, "wink "+latest+" is available (this is "+n.Version+"). To upgrade, "+n.Upgrade())
	}
	if todo.checkSkills && n.SkillsOutdated() {
		lines = append(lines, skillsNotice)
	}
	return lines
}

// claim records what is due and returns it, or returns nothing when nothing is due or nothing can be
// recorded.
func (n Notifier) claim(ctx context.Context, latest string) duties {
	before, ok := n.load()
	if !ok || n.due(before, latest) == (duties{}) {
		return duties{}
	}
	if os.MkdirAll(n.Dir, 0o700) != nil {
		return duties{}
	}
	// Another wink that has the lock is doing the same, so there is no waiting for it.
	unlock, err := fsutil.Lock(ctx, filepath.Join(n.Dir, lockFile), 0)
	if err != nil {
		return duties{}
	}
	defer unlock()
	// It may also have just finished.
	now, ok := n.load()
	if !ok {
		return duties{}
	}
	todo := n.due(now, latest)
	if todo.lookUp {
		now.LookedUpAt = n.Now
	}
	if todo.announce {
		now.AnnouncedAt = n.Now
	}
	if todo.checkSkills {
		now.SkillsCheckedAt, now.SkillsCheckedBy = n.Now, n.Version
	}
	if todo == (duties{}) || n.save(now) != nil {
		return duties{}
	}
	return todo
}

// RecordFailure lets the next lookup come after retryInterval instead of interval, for a lookup that
// ended at now without an answer. Whatever goes wrong here is left as it is: the day's wait remains.
func RecordFailure(dir string, now time.Time) {
	n := Notifier{Dir: dir}
	unlock, err := fsutil.Lock(context.Background(), filepath.Join(dir, lockFile), time.Second)
	if err != nil {
		return
	}
	defer unlock()
	s, ok := n.load()
	if !ok {
		return
	}
	s.LookedUpAt = now.Add(retryInterval - interval)
	_ = n.save(s)
}

func (n Notifier) due(s state, latest string) duties {
	return duties{
		lookUp:      n.elapsed(s.LookedUpAt),
		announce:    newer(latest, n.Version) && n.elapsed(s.AnnouncedAt),
		checkSkills: s.SkillsCheckedBy != n.Version || n.elapsed(s.SkillsCheckedAt),
	}
}

// elapsed reports whether the interval since t is over. A time in the future is from a clock that
// was wrong, and would otherwise silence wink until then.
func (n Notifier) elapsed(t time.Time) bool {
	return t.After(n.Now) || n.Now.Sub(t) >= interval
}

// load returns the recorded state. A missing or damaged file is an empty state; ok is false when
// there may be one that cannot be read. It is not read again and again as fsutil.ReadFile does on
// Windows, because the command would wait for that.
func (n Notifier) load() (s state, ok bool) {
	content, err := os.ReadFile(filepath.Join(n.Dir, stateFile))
	if err != nil {
		return state{}, errors.Is(err, fs.ErrNotExist)
	}
	if json.Unmarshal(content, &s) != nil {
		return state{}, true
	}
	return s, true
}

// save records the state. The lock must be held. It writes over the file instead of replacing it as
// fsutil.ReplaceFile does, which on Windows can wait for another program that has the file open.
// Whoever reads half a state reads it again under the lock before acting on it.
func (n Notifier) save(s state) error {
	content, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(n.Dir, stateFile), append(content, '\n'), 0o600)
}

// latest is the version that the last lookup found, or "".
func (n Notifier) latest() string {
	content, err := os.ReadFile(filepath.Join(n.Dir, releaseFile))
	if err != nil {
		return ""
	}
	var found release
	if json.Unmarshal(content, &found) != nil || !releaseVersion.MatchString(found.Version) {
		return ""
	}
	return found.Version
}

// newer reports whether release a comes after release b.
func newer(a, b string) bool {
	if !releaseVersion.MatchString(a) || !releaseVersion.MatchString(b) {
		return false
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range as {
		// releaseVersion lets through only numbers that fit.
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x > y
		}
	}
	return false
}
