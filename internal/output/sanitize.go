package output

import (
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
		case unicode.IsControl(r), r >= '\u202a' && r <= '\u202e', r >= '\u2066' && r <= '\u2069':
			return -1
		default:
			return r
		}
	}, s)
}
