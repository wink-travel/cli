package api

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"

	"github.com/wink-travel/cli/internal/output"
)

// tracer writes what --debug shows. Without a writer it says nothing.
type tracer struct {
	w io.Writer
	r *redactor
}

func (t tracer) line(prefix, format string, a ...any) {
	if t.w == nil {
		return
	}
	// Blanked after cleaning, so that a control character inside an echoed secret cannot hide it. A
	// trace that cannot be written must not fail the request.
	_, _ = fmt.Fprintln(t.w, prefix+t.r.text(output.Sanitize(fmt.Sprintf(format, a...))))
}

func (t tracer) headers(prefix string, header http.Header) {
	for _, name := range slices.Sorted(maps.Keys(header)) {
		t.line(prefix, "%s: %s", name, t.r.header(name, header[name]))
	}
}
