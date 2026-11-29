package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/output"
)

func TestTimeoutFlag(t *testing.T) {
	flag := NewRootCommand(testInfo, output.IO{}).PersistentFlags().Lookup("timeout")
	if flag == nil || flag.DefValue != "1m0s" {
		t.Fatalf("%+v", flag)
	}
	for _, value := range []string{"5s", "2m", "500ms"} {
		if got := invoke(false, "version", "--timeout", value); got.code != 0 {
			t.Errorf("%s: %+v", value, got)
		}
	}
	for _, value := range []string{"0", "0s", "-1s", "soon", "5", ""} {
		got := invoke(false, "version", "--timeout="+value)
		if got.code != 2 || !strings.Contains(got.stderr, "timeout") {
			t.Errorf("%q: %+v", value, got)
		}
	}
	// The value of --timeout is not mistaken for anything else when an error is reported.
	if got := invoke(true, "bogus", "--timeout", "5s", "-o", "json"); !strings.HasPrefix(got.stderr, "{") {
		t.Errorf("%+v", got)
	}
}
