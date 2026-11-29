//go:build darwin || linux

package credential

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

const fullDiskDir = "WINK_TEST_FULL_DISK_DIR"

// TestHelperFullDisk is a process that can make files but hardly write them, as on a full disk. It
// does nothing unless the test below started it: the limit holds for every file a process writes,
// those of the test run itself too.
func TestHelperFullDisk(t *testing.T) {
	dir := os.Getenv(fullDiskDir)
	if dir == "" {
		t.Skip("run by TestCanSaveNeedsRoomForALogin")
	}
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	small := limit
	small.Cur = 16
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &small); err != nil {
		t.Fatal(err)
	}
	// Lifted before the process ends, which writes files of its own, such as those of coverage.
	defer func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Error(err)
		}
	}()
	code(t, NewStore(Options{Dir: dir}).CanSave(profileA), clierr.General, "cannot be saved")
}

func TestCanSaveNeedsRoomForALogin(t *testing.T) {
	f := saved(t, true)
	before := len(entries(t, f.dir))
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperFullDisk$") //nolint:gosec // this test binary
	child.Env = append(os.Environ(), fullDiskDir+"="+f.dir)
	if output, err := child.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, output)
	}
	if got := entries(t, f.dir); len(got) != before {
		t.Errorf("left %v", got)
	}
}
