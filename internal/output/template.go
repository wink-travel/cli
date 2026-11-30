package output

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
	"text/template"

	"github.com/wink-travel/cli/internal/clierr"
)

func parseTemplate(text string) (*template.Template, error) {
	parsed, err := template.New("output").Funcs(comparisons()).Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, clierr.Usagef("invalid --template: %v", err)
	}
	return parsed, nil
}

func writeTemplate(w io.Writer, text string, data any) error {
	parsed, err := parseTemplate(text)
	if err != nil {
		return err
	}
	if err := parsed.Execute(w, templateValue(data)); err != nil {
		return clierr.Usagef("--template: %s", Sanitize(err.Error()))
	}
	return nil
}

// decimal is a number with a fraction or exponent. It prints without exponent notation, which
// float64 would use from a million upwards.
type decimal float64

// Format writes the plain notation for a bare %v or %s, with or without a width, and otherwise
// formats the number as a float64: precision, sign and zero padding mean something else for text.
func (d decimal) Format(state fmt.State, verb rune) {
	var value any = float64(d)
	_, precise := state.Precision()
	numeric := precise || state.Flag('0') || state.Flag('+') || state.Flag(' ')
	if !numeric && (verb == 'v' || verb == 's') {
		value, verb = strconv.FormatFloat(float64(d), 'f', -1, 64), 's'
	}
	// A template writes through fmt, which has nowhere to report a failed write from here.
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), value)
}

// templateValue returns a copy of data whose numbers can be compared in a template.
func templateValue(value any) any {
	return mapValue(value, func(leaf any) any {
		number, ok := leaf.(json.Number)
		if !ok {
			return leaf
		}
		if whole, err := number.Int64(); err == nil {
			return whole
		}
		if !strings.ContainsAny(number.String(), ".eE") {
			if huge, ok := new(big.Int).SetString(number.String(), 10); ok {
				return huge
			}
		}
		if value, err := number.Float64(); err == nil {
			return decimal(value)
		}
		return number
	})
}
