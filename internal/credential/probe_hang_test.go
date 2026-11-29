package credential

import (
	"context"
	"strings"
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

// The message must not name wink's own limit when it was the caller's that ran out.
func TestACallersDeadlineIsNotReportedAsTheKeychainLimit(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	viaLibrary := library(func() (string, error) { <-release; return "", nil })
	viaTool := &securityKeyring{limit: time.Minute, run: func(c context.Context, _ string, _ ...string) (programResult, error) {
		<-c.Done()
		return programResult{}, c.Err()
	}}
	for name, k := range map[string]Keyring{"library": viaLibrary, "tool": viaTool} {
		short, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		_, err := k.Get(short, profileA)
		cancel()
		if err == nil || !strings.Contains(err.Error(), "did not answer in time") || strings.Contains(err.Error(), "1m0s") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
