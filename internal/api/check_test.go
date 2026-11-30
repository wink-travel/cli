package api

import (
	"net/http"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestCheckPath(t *testing.T) {
	if err := CheckPath("/api/x%20y"); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"api/x", "//x", "/a/..", "/{x}", "/a b", "/a?b"} {
		if clierr.CodeOf(CheckPath(bad)) != clierr.Usage {
			t.Errorf("%q", bad)
		}
	}
}

func TestCheckMethod(t *testing.T) {
	if err := CheckMethod("PATCH"); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "NO METHOD"} {
		if clierr.CodeOf(CheckMethod(bad)) != clierr.Usage {
			t.Errorf("%q", bad)
		}
	}
}

func TestCheckHeaders(t *testing.T) {
	if err := CheckHeaders(http.Header{"X-A": {"1"}}); err != nil {
		t.Error(err)
	}
	if clierr.CodeOf(CheckHeaders(http.Header{"Host": {"x"}})) != clierr.Usage {
		t.Error("Host")
	}
}
