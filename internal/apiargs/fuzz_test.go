package apiargs

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func noFiles(string) ([]byte, error) { return nil, errors.New("no files in a fuzz run") }

// Any -f and -F values either give a usage error or fields whose body is one valid JSON object that
// holds every key once.
func FuzzParseFields(f *testing.F) {
	for _, seed := range []string{"a=1", "a=true", "a=null", "a=-0.5", "a=01", "a=1e400", "a= 1", "a=", "=x", "a", "a=b=c", "a=\"q\"", "a=[1]", "a={}", "a=@x", "a=<>&", "k=\u2028"} {
		f.Add(seed, seed)
	}
	f.Fuzz(func(t *testing.T, rawArg, typedArg string) {
		fields, err := ParseFields([]string{rawArg}, []string{typedArg}, noFiles)
		if err != nil {
			return
		}
		body := Body(fields)
		if len(fields) == 0 {
			if body != nil {
				t.Fatalf("a body %q from no fields", body)
			}
			return
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(body, &object); err != nil {
			t.Fatalf("body is not a JSON object: %q: %v", body, err)
		}
		if len(object) != len(fields) {
			t.Fatalf("%d keys in the body for %d fields", len(object), len(fields))
		}
		for _, field := range fields {
			if _, ok := object[field.Key]; !ok {
				t.Fatalf("key %q lost from %q", field.Key, body)
			}
		}
	})
}

// A -F value that is a JSON literal or number is sent as written; every other value, and every -f
// value, is sent as a string that reads back as what was typed.
func FuzzTypedValue(f *testing.F) {
	for _, seed := range []string{"true", "false", "null", "42", "-1.50", "12345678901234567890", "1e5", "0x10", "", " 7", "7 ", "NaN", "\"s\"", "text", "@-"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if strings.HasPrefix(value, "@") || !utf8.ValidString(value) {
			return // a file reference, which the fuzz run has none of; or text ParseFields refuses
		}
		for _, typed := range []bool{false, true} {
			got := field("k", value, typed)
			if !json.Valid(got.JSON) {
				t.Fatalf("typed=%v %q: invalid JSON %q", typed, value, got.JSON)
			}
			if got.Text != value {
				t.Fatalf("the query form changed %q into %q", value, got.Text)
			}
			if !typed || !isLiteral(value) {
				var text string
				if err := json.Unmarshal(got.JSON, &text); err != nil || text != value {
					t.Fatalf("typed=%v %q: reads back as %q (%v)", typed, value, text, err)
				}
				continue
			}
			if !bytes.Equal(got.JSON, []byte(value)) {
				t.Fatalf("literal %q was rewritten as %q", value, got.JSON)
			}
		}
	})
}
