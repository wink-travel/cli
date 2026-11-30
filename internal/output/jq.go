package output

import (
	"errors"
	"fmt"

	"github.com/itchyny/gojq"

	"github.com/wink-travel/cli/internal/clierr"
)

func compileJQ(query string) (*gojq.Code, error) {
	parsed, err := gojq.Parse(query)
	if err != nil {
		return nil, clierr.Usagef("invalid --jq expression: %v", err)
	}
	code, err := gojq.Compile(parsed)
	if err != nil {
		return nil, clierr.Usagef("invalid --jq expression: %v", err)
	}
	return code, nil
}

// writeJQ prints each result of the query on its own line, strings without quotes. The query gets
// no environment, so it cannot print a token held in a variable.
func writeJQ(out IO, query string, data any) error {
	code, err := compileJQ(query)
	if err != nil {
		return err
	}
	results := code.Run(data)
	for {
		value, ok := results.Next()
		if !ok {
			return nil
		}
		if err, failed := value.(error); failed {
			var halt *gojq.HaltError
			if errors.As(err, &halt) && halt.Value() == nil {
				return nil
			}
			return clierr.Usagef("--jq: %s", Sanitize(err.Error()))
		}
		if err := writeJQValue(out, value); err != nil {
			return err
		}
	}
}

func writeJQValue(out IO, value any) error {
	if text, ok := value.(string); ok {
		_, err := fmt.Fprintln(out.Out, text)
		return err
	}
	return writeJSON(out.Out, value, out.TTY)
}
