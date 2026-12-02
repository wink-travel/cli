package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/output"
)

// answerShape is what an operation knows of its answer that a table needs. The zero value is a
// command that knows nothing, such as "wink api".
type answerShape struct {
	// columns are the fields that a table shows by default.
	columns []string
	// paged is set when the answer is a page of a list, whose rows a table shows.
	paged bool
	// merged is set when the answer holds every page, so that no page is left to be told of.
	merged bool
}

// asksForTable reports whether the options show the answer as a table.
func asksForTable(o output.Options) bool {
	return o.Format == output.Table || o.Format == "" && len(o.Columns) > 0 && o.JQ == "" && o.Template == ""
}

// page is the part of a page that a table needs.
type page struct {
	Content                           json.RawMessage
	Number, TotalPages, TotalElements int
}

// rowsOfPage returns the rows of a page and the line that tells of the rest, which is empty when the page
// is the only one or the answer holds every page. It reports false for an answer that is no page, which
// is then shown as it is.
func rowsOfPage(body []byte, merged bool) ([]byte, string, bool) {
	var p page
	if json.Unmarshal(body, &p) != nil {
		return nil, "", false
	}
	var rows []json.RawMessage
	if json.Unmarshal(p.Content, &rows) != nil || rows == nil {
		return nil, "", false
	}
	note := ""
	if !merged && p.TotalPages > 1 {
		note = fmt.Sprintf("page %d of %d, %d items", p.Number+1, p.TotalPages, p.TotalElements)
	}
	return bytes.Clone(p.Content), note, true
}

// tableAnswer applies the shape of an answer to what a table shows: the default columns, and the rows
// of a page with the line that tells of the others, which goes to standard error.
func (s *session) tableAnswer(cmd *cobra.Command, options output.Options, body []byte, shape answerShape) ([]byte, output.Options) {
	options.DefaultColumns = shape.columns
	if !shape.paged || !asksForTable(options) {
		return body, options
	}
	rows, note, isPage := rowsOfPage(body, shape.merged)
	if !isPage {
		return body, options
	}
	if note != "" {
		say(cmd, "%s", note)
	}
	return rows, options
}
