package output

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

const columnPadding = 2

func writeTable(out IO, o Options, data any) error {
	header, rows, err := grid(data, o.Columns, o.DefaultColumns)
	if err != nil {
		return err
	}
	var aligned bytes.Buffer
	writer := tabwriter.NewWriter(&aligned, 0, 0, columnPadding, ' ', 0)
	if header != nil {
		rows = append([][]string{header}, rows...)
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(writer, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	if err := writer.Flush(); err != nil {
		return err
	}
	text := aligned.String()
	// Colour is added after alignment, so the codes do not count towards column widths.
	if header != nil && colorEnabled(out, o) {
		first, rest, _ := strings.Cut(text, "\n")
		text = bold + first + reset + "\n" + rest
	}
	_, err = io.WriteString(out.Out, text)
	return err
}
