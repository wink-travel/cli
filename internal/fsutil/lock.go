package fsutil

import (
	"context"
	"time"

	"github.com/gofrs/flock"
)

const lockRetry = 20 * time.Millisecond

// Lock takes the lock file at path, waiting up to timeout, so that one wink process at a time does
// what it guards.
func Lock(path string, timeout time.Duration) (unlock func(), err error) {
	lockFile := flock.New(path)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if _, err := lockFile.TryLockContext(ctx, lockRetry); err != nil {
		return nil, err
	}
	// The lock goes away with the process, so a failure to release it harms nothing.
	return func() { _ = lockFile.Unlock() }, nil
}
