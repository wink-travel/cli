package api

import (
	"net/http"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// CheckPath reports a path that a request would refuse, for a caller that has to know before it
// sends anything.
func CheckPath(path string) error {
	// The server is not part of the rules, so any will do.
	const server = "https://server.invalid"
	_, _, err := resolveURL(config.Hosts{API: server, Integrations: server, IAM: server}, AutoHost, path, nil)
	return err
}

// CheckMethod reports a method that a request would refuse.
func CheckMethod(method string) error {
	if !isToken(method) {
		return clierr.Usagef("invalid method %q", method)
	}
	return nil
}

// CheckHeaders reports headers that a request would refuse.
func CheckHeaders(header http.Header) error {
	_, err := headers(Request{Header: header}, "")
	return err
}
