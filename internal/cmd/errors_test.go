package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func validationError() *clierr.Error {
	err := clierr.FromStatus(400, "Bad Request", "Validation failed")
	err.Reason, err.RequestID = "rate.invalid", "req-1"
	err.Fields = map[string]string{"name": "must not be blank", "age": "too small"}
	return err
}

func TestErrorsCarryFieldsAndRequestID(t *testing.T) {
	got := failingWith(false, validationError())
	var body struct {
		Error struct {
			Code      string            `json:"code"`
			RequestID string            `json:"requestId"`
			Fields    map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(got.stderr), &body); err != nil {
		t.Fatalf("%v: %q", err, got.stderr)
	}
	if got.code != 2 || body.Error.Code != "rate.invalid" || body.Error.RequestID != "req-1" || body.Error.Fields["name"] != "must not be blank" {
		t.Errorf("%+v", got)
	}
	want := "Error: Validation failed\n  age: too small\n  name: must not be blank\n  request id: req-1\n"
	if text := failingWith(true, validationError()); !strings.HasPrefix(text.stderr, want) {
		t.Errorf("text = %q", text.stderr)
	}
}

func TestPlainErrorsHaveNoExtraMembers(t *testing.T) {
	got := failingWith(false, clierr.FromStatus(500, "x", "boom"))
	for _, member := range []string{"code", "requestId", "fields"} {
		if strings.Contains(got.stderr, `"`+member+`"`) {
			t.Errorf("%s in %q", member, got.stderr)
		}
	}
}

func TestFieldsCannotAddLines(t *testing.T) {
	err := validationError()
	err.RequestID = "r\nError: forged"
	err.Fields = map[string]string{"a\nError: forged": "b\nError: forged\x1b[2J"}
	got := failingWith(true, err)
	if strings.Count(got.stderr, "\nError:") != 0 || strings.Contains(got.stderr, "\x1b") || strings.Count(got.stderr, "\n") != 4 {
		t.Errorf("%q", got.stderr)
	}
}
