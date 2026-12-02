// Package output renders the results of wink commands.
package output

import (
	"io"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// Format is an output format.
type Format string

// The formats of -o. The empty Format means "pick by destination and data".
const (
	JSON  Format = "json"
	YAML  Format = "yaml"
	Table Format = "table"
	Text  Format = "text"
)

var formats = []Format{JSON, YAML, Table, Text}

// IO is where output goes and what is known about that place.
type IO struct {
	// In is where answers to questions come from; nil when there is nowhere.
	In       io.Reader
	InTTY    bool
	Out, Err io.Writer
	// TTY and ErrTTY report whether Out and Err are terminals.
	TTY    bool
	ErrTTY bool
	Getenv func(string) string
}

// Options are the output flags of one invocation.
type Options struct {
	Format   Format
	JQ       string
	Template string
	Columns  []string
	// DefaultColumns are the columns of a table of a list that --columns does not name. They are
	// not asked for, so they neither choose the table nor conflict with a filter.
	DefaultColumns []string
	NoColor        bool
}

// Result is what a command returns. Line, when set, is the text form of Data.
type Result struct {
	Data any
	Line string
}

// Validate reports flag values and combinations that can never work.
func Validate(o Options) error {
	if o.Format != "" && !slices.Contains(formats, o.Format) {
		return clierr.Usagef("unknown output format %q: use one of %s", o.Format, formatList())
	}
	filters := 0
	for _, set := range []bool{o.JQ != "", o.Template != "", len(o.Columns) > 0} {
		if set {
			filters++
		}
	}
	switch {
	case filters > 1:
		return clierr.Usagef("--jq, --template and --columns cannot be combined")
	case o.JQ != "" && o.Format != "" && o.Format != JSON:
		return clierr.Usagef("--jq only works with -o json, not -o %s", o.Format)
	case o.Template != "" && o.Format != "":
		return clierr.Usagef("--template cannot be combined with -o")
	case len(o.Columns) > 0 && o.Format != "" && o.Format != Table:
		return clierr.Usagef("--columns only works with -o table, not -o %s", o.Format)
	}
	return nil
}

// Formats lists the names of the output formats.
func Formats() []string {
	names := make([]string, len(formats))
	for i, f := range formats {
		names[i] = string(f)
	}
	return names
}

func formatList() string {
	return strings.Join(Formats(), ", ")
}

// Resolve returns the format to use.
func Resolve(o Options, tty, isList bool) (Format, error) {
	if err := Validate(o); err != nil {
		return "", err
	}
	switch {
	case o.Format != "":
		return o.Format, nil
	case o.JQ != "" || o.Template != "":
		return JSON, nil
	case len(o.Columns) > 0:
		return Table, nil
	case !tty:
		return JSON, nil
	case isList:
		return Table, nil
	default:
		return Text, nil
	}
}

// Render writes r to out.Out as the options ask.
func Render(out IO, o Options, r Result) error {
	data, err := normalize(r.Data)
	if err != nil {
		return err
	}
	_, isList := data.([]any)
	format, err := Resolve(o, out.TTY, isList && r.Line == "")
	if err != nil {
		return err
	}
	if out.TTY && (o.JQ != "" || o.Template != "") {
		// Cleaning the data turns line breaks inside values into spaces; cleaning the output
		// catches characters the filter itself creates.
		data = sanitizeValue(data)
		out.Out = terminalWriter{out.Out}
	}
	switch {
	case o.JQ != "":
		return writeJQ(out, o.JQ, data)
	case o.Template != "":
		return writeTemplate(out.Out, o.Template, data)
	}
	switch format {
	case JSON:
		if out.TTY {
			return writeJSON(escapingWriter{out.Out}, data, true)
		}
		return writeJSON(out.Out, data, true)
	case YAML:
		if out.TTY {
			return writeTerminalYAML(out.Out, data)
		}
		return writeYAML(out.Out, data)
	case Table:
		return writeTable(out, o, data)
	default:
		return writeText(out.Out, data, r.Line)
	}
}
