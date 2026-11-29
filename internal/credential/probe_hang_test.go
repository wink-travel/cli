package credential

import (
	"context"
	"testing"
	"time"
)

// hung answers only when the caller gives up.
type hung struct{}

func (hung) Get(c context.Context, _ string) (string, error) { <-c.Done(); return "", c.Err() }
func (hung) Set(c context.Context, _, _ string) error        { <-c.Done(); return c.Err() }
func (hung) Delete(c context.Context, _ string) error        { <-c.Done(); return c.Err() }

func TestCleaningUpAfterATrialDoesNotWaitLong(t *testing.T) {
	limit := cleanupLimit
	cleanupLimit = 100 * time.Millisecond
	defer func() { cleanupLimit = limit }()
	cancelled, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	started := time.Now()
	err := NewStore(Options{Dir: t.TempDir(), Keyring: hung{}}).Probe(cancelled)
	if err == nil || time.Since(started) > 2*time.Second {
		t.Errorf("%v after %v", err, time.Since(started))
	}
}
