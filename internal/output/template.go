package output

import (
	"encoding/json"
	"io"
	"math/big"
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
		if decimal, err := number.Float64(); err == nil {
			return decimal
		}
		return number
	})
}
