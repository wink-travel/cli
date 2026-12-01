package generate

import (
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	for _, c := range []struct {
		description, short, long string
		deprecated               bool
	}{
		{"Finds places, e.g. Bangkok. More.", "Finds places, e.g. Bangkok", "Finds places, e.g. Bangkok. More.", false},
		{"One, i.e. this one, etc. and vs. that", "One, i.e. this one, etc. and vs. that", "One, i.e. this one, etc. and vs. that", false},
		{"Version 2.0 of it.", "Version 2.0 of it", "Version 2.0 of it.", false},
		{"A line\r\n\nAnother.", "A line", "A line\n\nAnother.", false},
		{" Gone. ", "(deprecated) Gone", "Deprecated by the platform.\n\nGone.", true},
		{"", "Call the operation", "", false},
		{"", "(deprecated) Call the operation", "Deprecated by the platform.", true},
	} {
		short, long := help(c.description, c.deprecated)
		if short != c.short || long != c.long {
			t.Errorf("%q: %q, %q; want %q, %q", c.description, short, long, c.short, c.long)
		}
	}
}

func TestHelpIsSafe(t *testing.T) {
	short, long := help("A\u202e\x1b[2Jb\x07.", false)
	for _, s := range []string{short, long} {
		if strings.ContainsAny(s, "\u202e\x1b\x07") {
			t.Errorf("%q", s)
		}
	}
}
