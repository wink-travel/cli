package apiargs

import (
	"net/http"
	"strings"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

// ParseHeaders reads the values of -H, each "Name: value".
func ParseHeaders(values []string) (http.Header, error) {
	header := http.Header{}
	for _, line := range values {
		name, value, found := strings.Cut(line, ":")
		if !found {
			return nil, clierr.Usagef("a header must be written 'Name: value'")
		}
		header.Add(name, strings.TrimSpace(value))
	}
	return header, api.CheckHeaders(header)
}
