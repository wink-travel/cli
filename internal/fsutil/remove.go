package fsutil

import (
	"os"
	"runtime"
)

// Remove deletes a file that another wink process may be reading.
func Remove(path string) error {
	return whileBusy(runtime.GOOS, busyTimeout, func() error { return os.Remove(path) })
}
