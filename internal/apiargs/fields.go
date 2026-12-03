// Package apiargs turns the arguments of "wink api" into the parts of a request. Its messages never
// quote a value, which may be a secret.
package apiargs

import (
	"bytes"
	"cmp"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/wink-travel/cli/internal/clierr"
)

// stdinName is how "@-" names standard input.
const stdinName = "-"

// Field is one -f or -F.
type Field struct {
	Key string
	// Text is the form of the value in a query.
	Text string
	// JSON is the form of the value in a body.
	JSON json.RawMessage
}

// ParseFields reads the values of -f (raw) and -F (typed), sorted by key. read returns the content
// of the file a typed "@name" names; the name "-" is standard input.
func ParseFields(raw, typed []string, read func(name string) ([]byte, error)) ([]Field, error) {
	var fields []Field
	seen, stdinUsed := map[string]bool{}, false
	add := func(arg string, isTyped bool) error {
		key, value, found := strings.Cut(arg, "=")
		if !found || key == "" {
			return clierr.Usagef("a field must be written key=value")
		}
		if seen[key] {
			return clierr.Usagef("field %q is given twice: nested values and lists need --input", key)
		}
		// Encoding would silently replace what is not text, and two such keys would collapse into one.
		if !utf8.ValidString(arg) {
			return clierr.Usagef("field %q is not UTF-8 text: send other content with --input", key)
		}
		seen[key] = true
		name, isFile := strings.CutPrefix(value, "@")
		if !isTyped || !isFile {
			fields = append(fields, field(key, value, isTyped))
			return nil
		}
		if name == stdinName {
			if stdinUsed {
				return clierr.Usagef("standard input can be read only once")
			}
			stdinUsed = true
		}
		content, err := fileText(key, name, read)
		if err != nil {
			return err
		}
		fields = append(fields, field(key, content, false))
		return nil
	}
	for _, group := range []struct {
		args    []string
		isTyped bool
	}{{raw, false}, {typed, true}} {
		for _, arg := range group.args {
			if err := add(arg, group.isTyped); err != nil {
				return nil, err
			}
		}
	}
	slices.SortFunc(fields, func(a, b Field) int { return cmp.Compare(a.Key, b.Key) })
	return fields, nil
}

func fileText(key, name string, read func(string) ([]byte, error)) (string, error) {
	content, err := read(name)
	if err != nil {
		return "", clierr.Usagef("field %q: cannot read its file: %v", key, err)
	}
	// Encoding it would silently replace what is not text.
	if !utf8.Valid(content) {
		return "", clierr.Usagef("field %q: its file is not UTF-8 text: send such content with --input", key)
	}
	return string(content), nil
}

// field makes the field of a value. A typed value that is a JSON literal or number is sent as
// written, so that no digit is lost.
func field(key, value string, isTyped bool) Field {
	if isTyped && isLiteral(value) {
		return Field{Key: key, Text: value, JSON: json.RawMessage(value)}
	}
	return Field{Key: key, Text: value, JSON: encode(value)}
}

func isLiteral(value string) bool {
	switch value {
	case "true", "false", "null":
		return true
	case "":
		return false
	}
	number := value[0] == '-' || value[0] >= '0' && value[0] <= '9'
	return number && strings.TrimSpace(value) == value && json.Valid([]byte(value))
}

// encode writes v as JSON without escaping <, > and &. Strings and raw values that are valid cannot
// fail to encode.
func encode(v any) json.RawMessage {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return bytes.TrimSuffix(out.Bytes(), []byte("\n"))
}

// Body is the fields as a flat JSON object, or nil when there are none.
func Body(fields []Field) []byte {
	if len(fields) == 0 {
		return nil
	}
	object := map[string]json.RawMessage{}
	for _, f := range fields {
		object[f.Key] = f.JSON
	}
	return encode(object)
}

// AddTo returns q with the fields added.
func AddTo(q url.Values, fields []Field) url.Values {
	result := clone(q)
	for _, f := range fields {
		result.Add(f.Key, f.Text)
	}
	return result
}

func clone(q url.Values) url.Values {
	result := url.Values{}
	for key, values := range q {
		result[key] = slices.Clone(values)
	}
	return result
}
