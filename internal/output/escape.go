package output

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

// escapingWriter writes unsafe characters of an encoded document as \u escapes, so that a terminal
// does not act on them and no data is lost. They must all be inside quoted strings, where the escape
// means the same: JSON has them nowhere else, and writeTerminalYAML sees to it for YAML. Newlines
// and tabs are layout and stay. Each Write must hold whole characters.
type escapingWriter struct{ w io.Writer }

func (e escapingWriter) Write(p []byte) (int, error) {
	var safe strings.Builder
	for _, r := range string(p) {
		if isHidden(r) {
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

// writeTerminalYAML quotes every string that holds an unsafe character, then escapes them. The
// document is buffered because the YAML encoder writes in pieces, which could split a character.
func writeTerminalYAML(w io.Writer, data any) error {
	root := yamlNode(data)
	quoteUnsafe(root)
	var document bytes.Buffer
	if err := encodeYAML(&document, root); err != nil {
		return err
	}
	_, err := escapingWriter{w}.Write(document.Bytes())
	return err
}

// quoteUnsafe changes the style of nodes that writeTerminalYAML has just built for itself.
func quoteUnsafe(node *yaml.Node) {
	if node.Kind == yaml.ScalarNode && strings.ContainsFunc(node.Value, isHidden) {
		node.Style = yaml.DoubleQuotedStyle
	}
	for _, child := range node.Content {
		quoteUnsafe(child)
	}
}
