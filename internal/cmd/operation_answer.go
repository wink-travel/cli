package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/paginate"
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
	// rows, when set, reshapes a JSON answer before it is shown. A shortcut uses it.
	rows func([]byte) ([]byte, error)
}

// asksForTable reports whether the options show the answer as a table.
func asksForTable(o output.Options) bool {
	return o.Format == output.Table || o.Format == "" && len(o.Columns) > 0 && o.JQ == "" && o.Template == ""
}

// page is the part of a page that a table needs.
type page struct {
	Content                           json.RawMessage
	Number, TotalPages, TotalElements int
	Size                              int
	Last                              bool
	// Page is the page of an answer that holds it next to other members.
	Page *page
}

// rowsOfPage returns the rows of a page and the line that tells of the rest, which is empty when the page
// is the only one or the answer holds every page. It reports false for an answer that is no page, which
// is then shown as it is.
func rowsOfPage(body []byte, merged bool) ([]byte, string, bool) {
	var p page
	if json.Unmarshal(body, &p) != nil {
		return nil, "", false
	}
	nested := p.Content == nil && p.Page != nil
	if nested {
		p = *p.Page
	}
	var rows []json.RawMessage
	if json.Unmarshal(p.Content, &rows) != nil || rows == nil {
		return nil, "", false
	}
	note := ""
	switch {
	case merged:
	// The totals of a nested page can be lower bounds: a full page that is not the last may go on.
	case nested && paginate.MayGoOn(len(rows), p.Size, 0, p.Last):
		note = fmt.Sprintf("page %d, %d rows: there may be more", p.Number+1, len(rows))
	case p.TotalPages > 1:
		note = fmt.Sprintf("page %d of %d, %d items", p.Number+1, p.TotalPages, p.TotalElements)
	}
	return bytes.Clone(p.Content), note, true
}

// tableAnswer applies the shape of an answer to what a table shows: the default columns, and the rows
// of a page, with the line that tells of the others. The caller says that line once the table is shown.
func tableAnswer(options output.Options, body []byte, shape answerShape) ([]byte, output.Options, string) {
	options.DefaultColumns = shape.columns
	if !shape.paged || !asksForTable(options) {
		return body, options, ""
	}
	rows, note, isPage := rowsOfPage(body, shape.merged)
	if !isPage {
		return body, options, ""
	}
	return rows, options, note
}
