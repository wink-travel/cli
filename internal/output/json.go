package output

import (
	"encoding/json"
	"io"
)

func writeJSON(w io.Writer, data any, indent bool) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if indent {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(data)
}
