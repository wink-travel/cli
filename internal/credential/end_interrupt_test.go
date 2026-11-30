package credential

import (
	"context"
	"errors"
	"testing"
)

// prompted is a keychain whose prompt is answered with an interrupt.
type prompted struct {
	*memoryKeyring
	interrupt context.CancelFunc
}

func (p prompted) Get(context.Context, string) (string, error) {
	p.interrupt()
	return "", context.Canceled
}

// What has not been read has not been handed over, so an interrupt must leave it.
func TestEndInterruptedBeforeTheLoginIsRead(t *testing.T) {
	for name, atThePrompt := range map[string]bool{"before it starts": false, "at the keychain prompt": true} {
		f, store := endable(t)
		before := f.content(t)
		stopped, stop := context.WithCancel(ctx)
		if atThePrompt {
			store = NewStore(Options{Dir: f.dir, Keyring: prompted{f.keyring, stop}})
		} else {
			stop()
		}
		got := end(stopped, store, profileA)
		stop()
		if !errors.Is(got.err, context.Canceled) || got.removed || got.calls != 0 || f.content(t) != before || len(f.keyring.items) != 1 {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
