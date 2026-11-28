package output

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// escapingWriter writes unsafe characters of encoded JSON as \u escapes, so that a terminal does
// not act on them and no data is lost. JSON allows them only inside strings, where the escape means
// the same. Each Write must hold whole characters, which json.Encoder's single Write does.
type escapingWriter struct{ w io.Writer }

func (e escapingWriter) Write(p []byte) (int, error) {
	var safe strings.Builder
	for _, r := range string(p) {
		if isUnsafe(r) && r != '\n' {
			// Every unsafe character is in the basic plane, so four digits are enough.
			fmt.Fprintf(&safe, `\u%04x`, r)
			continue
		}
		safe.WriteRune(r)
	}
	if _, err := io.WriteString(e.w, safe.String()); err != nil {
		return 0, err
	}
	return len(p), nil
}

// writeTerminalYAML removes unsafe characters from the finished document. It is buffered because
// the YAML encoder writes in pieces, which could split a character.
func writeTerminalYAML(w io.Writer, data any) error {
	var document bytes.Buffer
	if err := writeYAML(&document, data); err != nil {
		return err
	}
	_, err := terminalWriter{w}.Write(document.Bytes())
	return err
}
