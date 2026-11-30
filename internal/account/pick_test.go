package account

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
)

func two() []Account {
	return []Account{
		{ID: idOne, Name: "Fake Hotel One", UniqueID: "fake-one", Type: "HOTEL", Status: "ACTIVE"},
		{ID: idTwo, Name: "Fake Agency", UniqueID: "fake-agency", Type: "TRAVEL_AGENT", Status: "SUSPENDED"},
	}
}

func pick(input string, accounts []Account) (Account, string, error) {
	var out strings.Builder
	got, err := Pick(ctx, strings.NewReader(input), &out, accounts)
	return got, out.String(), err
}

func TestPickByNumber(t *testing.T) {
	got, out, err := pick("2\n", two())
	if err != nil || got.ID != idTwo {
		t.Errorf("%+v, %v", got, err)
	}
	for _, part := range []string{"1)", "Fake Hotel One", "fake-one", "HOTEL", "ACTIVE", "2)", "Fake Agency", "TRAVEL_AGENT", "SUSPENDED"} {
		if !strings.Contains(out, part) {
			t.Errorf("%q is not shown in %q", part, out)
		}
	}
	if got, _, err = pick(" 1 \r\n", two()); err != nil || got.ID != idOne {
		t.Errorf("%+v, %v", got, err)
	}
}

func TestPickAsksAgain(t *testing.T) {
	got, out, err := pick("x\n9\n0\n-1\n1\n", two())
	if err != nil || got.ID != idOne || strings.Count(out, "from 1 to 2") != 4 {
		t.Errorf("%+v, %v, %q", got, err, out)
	}
}

func TestPickCancels(t *testing.T) {
	for _, input := range []string{"\n", "", "2", "x\n"} {
		_, _, err := pick(input, two())
		code(t, err, clierr.General, "cancelled")
	}
}

// never is a person who does not answer.
type never struct{ done chan struct{} }

func (n never) Read([]byte) (int, error) {
	<-n.done
	return 0, io.EOF
}

func TestPickStopsWhenInterrupted(t *testing.T) {
	in := never{make(chan struct{})}
	defer close(in.done)
	cancelled, cancel := context.WithCancel(ctx)
	time.AfterFunc(20*time.Millisecond, cancel)
	result := make(chan error, 1)
	go func() {
		_, err := Pick(cancelled, in, io.Discard, two())
		result <- err
	}()
	select {
	case err := <-result:
		code(t, err, clierr.General, "cancelled")
	case <-time.After(5 * time.Second):
		t.Fatal("the interrupt did not end the wait")
	}
	// An interrupt that has already arrived wins over an answer.
	_, err := Pick(cancelled, strings.NewReader("1\n"), io.Discard, two())
	code(t, err, clierr.General, "cancelled")
}

func TestPickShowsServerTextHarmlessly(t *testing.T) {
	odd := []Account{{ID: idOne, Name: "Evil\x1b[2J\nName", UniqueID: "u\u202e", Type: "T\r", Status: "S\t"}}
	_, out, err := pick("1\n", odd)
	if err != nil || strings.ContainsAny(out, "\x1b\r\u202e") || strings.Count(out, "\n") != 1 {
		t.Errorf("%q, %v", out, err)
	}
}

func TestPickLeavesOutWhatCannotBeChosen(t *testing.T) {
	got, out, err := pick("1\n", append([]Account{{ID: "../x", Name: "Odd"}}, two()...))
	if err != nil || got.ID != idOne || strings.Contains(out, "Odd") {
		t.Errorf("%+v, %v, %q", got, err, out)
	}
	in := strings.NewReader("1\n")
	_, err = Pick(ctx, in, io.Discard, []Account{{ID: "../x"}})
	code(t, err, clierr.NotFound, "no account")
	if in.Len() != 2 {
		t.Error("it read although there was nothing to choose")
	}
}
