package clierr

import (
	"errors"
	"fmt"
	"testing"
)

func TestFromStatusMapsToExitCode(t *testing.T) {
	cases := map[int]int{400: 2, 401: 3, 403: 4, 404: 5, 422: 2, 429: 6, 500: 7, 502: 7, 503: 7, 409: 1, 418: 1}
	for status, want := range cases {
		err := FromStatus(status, "title", "detail")
		if got := CodeOf(err); got != want {
			t.Errorf("status %d: code = %d, want %d", status, got, want)
		}
		if err.Status != status {
			t.Errorf("status %d: Status = %d", status, err.Status)
		}
	}
}

func TestCodeOf(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 0},
		{errors.New("plain"), 1},
		{fmt.Errorf("x: %w", Usagef("y %d", 1)), 2},
	}
	for _, c := range cases {
		if got := CodeOf(c.err); got != c.want {
			t.Errorf("CodeOf(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}

func TestErrorPrefersDetailOverTitle(t *testing.T) {
	if got := (&Error{Title: "Not Found", Detail: "no such webhook"}).Error(); got != "no such webhook" {
		t.Errorf("got %q", got)
	}
	if got := (&Error{Title: "Not Found"}).Error(); got != "Not Found" {
		t.Errorf("got %q", got)
	}
}

func TestCodesListsEveryExitCodeInOrder(t *testing.T) {
	codes := Codes()
	if len(codes) != 8 {
		t.Fatalf("got %d codes", len(codes))
	}
	for i, c := range codes {
		if c.Code != i || c.Meaning == "" {
			t.Errorf("codes[%d] = %+v", i, c)
		}
	}
}
