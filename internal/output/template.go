package output

import (
	"encoding/json"
	"io"
	"math/big"
	"strconv"
	"strings"
	"text/template"

	"github.com/wink-travel/cli/internal/clierr"
)

func writeTemplate(w io.Writer, text string, data any) error {
	parsed, err := template.New("output").Funcs(comparisons()).Option("missingkey=error").Parse(text)
	if err != nil {
		return clierr.Usagef("invalid --template: %v", err)
	}
	if err := parsed.Execute(w, templateValue(data)); err != nil {
		return clierr.Usagef("--template: %s", Sanitize(err.Error()))
	}
	return nil
}

// decimal is a number with a fraction or exponent. It prints without exponent notation, which
// float64 would use from a million upwards.
type decimal float64

func (d decimal) String() string {
	return strconv.FormatFloat(float64(d), 'f', -1, 64)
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
