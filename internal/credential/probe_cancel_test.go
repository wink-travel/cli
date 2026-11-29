package credential

import (
	"context"
	"testing"
)

// interrupted keeps what is written and then cancels, as a Ctrl-C just after a keychain write does.
type interrupted struct {
	*memoryKeyring
	cancel context.CancelFunc
}

func (k interrupted) Get(c context.Context, account string) (string, error) {
	if err := c.Err(); err != nil {
		return "", err
	}
	return k.memoryKeyring.Get(c, account)
}

func (k interrupted) Set(c context.Context, account, value string) error {
	if err := k.memoryKeyring.Set(c, account, value); err != nil {
		return err
	}
	k.cancel()
	return c.Err()
}

func (k interrupted) Delete(c context.Context, account string) error {
	if err := c.Err(); err != nil {
		return err
	}
	return k.memoryKeyring.Delete(c, account)
}

func TestAnInterruptedTrialLeavesNoKey(t *testing.T) {
	f := newFixture(t)
	cancelled, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := NewStore(Options{Dir: f.dir, Keyring: interrupted{f.keyring, cancel}}).Probe(cancelled)
	if err == nil || len(f.keyring.items) != 0 {
		t.Errorf("%v, %d keys left", err, len(f.keyring.items))
	}
}
