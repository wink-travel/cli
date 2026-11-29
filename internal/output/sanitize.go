package output

import (
	"io"
	"strings"
	"unicode"
)

// Sanitize makes a string safe to show on one line of a terminal: server data must not be able to
// move the cursor, retitle the window or reorder the text around it.
func Sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return ' '
		case isUnsafe(r):
			return -1
		default:
			return r
		}
	}, s)
}

// isUnsafe reports control characters and the bidirectional overrides.
func isUnsafe(r rune) bool {
	return unicode.IsControl(r) || r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}

// isHidden reports the unsafe characters other than the newlines and tabs that lay out text.
func isHidden(r rune) bool {
	return isUnsafe(r) && r != '\n' && r != '\t'
}

// terminalWriter drops unsafe characters from text on its way to a terminal and keeps newlines and
// tabs. It is the last step, so nothing a filter computes can get around it.
type terminalWriter struct{ w io.Writer }

func (t terminalWriter) Write(p []byte) (int, error) {
	safe := strings.Map(func(r rune) rune {
		if isHidden(r) {
			return -1
		}
		return r
	}, string(p))
	if _, err := io.WriteString(t.w, safe); err != nil {
		return 0, err
	}
	return len(p), nil
}
