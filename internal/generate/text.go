package generate

import (
	"strings"

	"github.com/wink-travel/cli/internal/output"
)

// abbreviations end with a period that ends no sentence.
var abbreviations = []string{"e.g.", "i.e.", "etc.", "vs."}

// help is the one-line and the whole help of an operation, from its description in the spec.
func help(description string, deprecated bool) (short, long string) {
	lines := strings.Split(description, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(output.Sanitize(line), " ")
	}
	long = strings.TrimSpace(strings.Join(lines, "\n"))
	first, _, _ := strings.Cut(long, "\n")
	short = firstSentence(first)
	if short == "" {
		short = "Call the operation"
	}
	if deprecated {
		short = "(deprecated) " + short
		long = strings.TrimSpace("Deprecated by the platform.\n\n" + long)
	}
	return short, long
}

// firstSentence is line up to its first sentence end, without the period.
func firstSentence(line string) string {
	for i := range len(line) {
		if line[i] != '.' || i+1 < len(line) && line[i+1] != ' ' {
			continue
		}
		if upTo := strings.ToLower(line[:i+1]); !endsWith(upTo, abbreviations...) {
			return line[:i]
		}
	}
	return line
}
