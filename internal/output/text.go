package output

import (
	"fmt"
	"io"
	"strings"
)

// writeText writes tab-separated lines without a header, for cut and awk.
func writeText(w io.Writer, data any, line string) error {
	if line != "" {
		_, err := fmt.Fprintln(w, Sanitize(line))
		return err
	}
	_, rows, err := grid(data, nil, nil)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return nil
}
