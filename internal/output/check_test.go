package output

import (
	"bytes"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestCheck(t *testing.T) {
	for _, bad := range []Options{{JQ: ".["}, {JQ: "$nope"}, {Template: "{{"}, {JQ: ".", Template: "x"}} {
		if clierr.CodeOf(Check(bad)) != clierr.Usage {
			t.Errorf("%+v: %v", bad, Check(bad))
		}
	}
	// What only the data can show is not refused here.
	for _, good := range []Options{{}, {JQ: ".a.b"}, {Template: "{{.nope}}"}, {Format: Table, Columns: []string{"x"}}} {
		if err := Check(good); err != nil {
			t.Errorf("%+v: %v", good, err)
		}
	}
}

func TestTerminal(t *testing.T) {
	var out bytes.Buffer
	n, err := Terminal(&out).Write([]byte("a\x1b[31m\tb\n\u202ec"))
	if err != nil || n != len("a\x1b[31m\tb\n\u202ec") || out.String() != "a[31m\tb\nc" {
		t.Errorf("%d %v %q", n, err, out.String())
	}
}
