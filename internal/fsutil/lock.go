package fsutil

import (
	"context"
	"time"

	"github.com/gofrs/flock"
)

const lockRetry = 20 * time.Millisecond

// Lock takes the lock file at path, waiting up to timeout, so that one wink process at a time does
// what it guards. A free lock is taken whatever ctx says, so that cleaning up after an interrupt
// still works; only the wait ends with ctx.
func Lock(ctx context.Context, path string, timeout time.Duration) (unlock func(), err error) {
	lockFile := flock.New(path)
	locked, err := lockFile.TryLock()
	if err == nil && !locked {
		waiting, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		_, err = lockFile.TryLockContext(waiting, lockRetry)
	}
	if err != nil {
		return nil, err
	}
	// The lock goes away with the process, so a failure to release it harms nothing.
	return func() { _ = lockFile.Unlock() }, nil
}
