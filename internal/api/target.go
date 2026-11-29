// Package api is the one HTTP layer for calls to the Wink Platform.
package api

import (
	"errors"
	"net/url"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// Host names the server a request goes to.
type Host int

// The platform's hosts. AutoHost picks APIHost or IntegrationsHost from the path.
const (
	AutoHost Host = iota
	APIHost
	IntegrationsHost
	IAMHost
)

// resolveURL builds the URL of a request and says which host it chose. path is the escaped path;
// nothing in it can change the server that is asked.
func resolveURL(hosts config.Hosts, host Host, path string, query url.Values) (*url.URL, Host, error) {
	segments, err := splitPath(path)
	if err != nil {
		return nil, host, err
	}
	if host == AutoHost {
		host = route(segments)
	}
	base, err := baseURL(hosts, host)
	if err != nil {
		return nil, host, err
	}
	target := &url.URL{
		Scheme:   base.Scheme,
		Host:     base.Host,
		Path:     "/" + strings.Join(segments, "/"),
		RawPath:  path,
		RawQuery: query.Encode(),
	}
	// url.URL drops RawPath when it holds a character that needs escaping, and escapes the decoded
	// path instead, which would turn an escaped ";" or "," into a delimiter.
	if target.EscapedPath() != path {
		return nil, host, refusePath(path, "write characters such as é, { and | as %XX escapes")
	}
	return target, host, nil
}

// splitPath returns the decoded segments of a path that is safe to send.
func splitPath(path string) ([]string, error) {
	refuse := func(why string) ([]string, error) { return nil, refusePath(path, why) }
	switch {
	case !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//"):
		return refuse("it must start with a single /")
	case strings.ContainsFunc(path, func(r rune) bool { return r <= ' ' || r == 0x7f || r == '\\' }):
		return refuse("it cannot hold spaces, control characters or backslashes")
	case strings.ContainsAny(path, "?#"):
		return refuse("give the query separately, and escape ? and #")
	}
	segments := strings.Split(path[1:], "/")
	for i, segment := range segments {
		decoded, err := url.PathUnescape(segment)
		switch {
		case err != nil:
			return refuse("it has a broken % escape")
		case decoded == "." || decoded == "..":
			return refuse("it cannot hold . or .. segments")
		case strings.ContainsAny(decoded, "/\\"):
			return refuse("a segment cannot hold an escaped slash")
		}
		segments[i] = decoded
	}
	return segments, nil
}

// refusePath leaves out of its message what may be secret: a query, a fragment, and all of a path
// with an @ in it, which may carry a password.
func refusePath(path, why string) error {
	shown := path
	// This looks before cutting, since a ? or # inside a password would take the @ away. An address
	// can sit anywhere in a mistyped path, so no attempt is made to tell a harmless @ apart.
	if strings.Contains(path, "@") || strings.Contains(path, "%40") {
		shown = redacted
	} else if i := strings.IndexAny(shown, "?#"); i >= 0 {
		shown = shown[:i] + "…"
	}
	return clierr.Usagef("invalid path %q: %s", shown, why)
}

// route sends channel-manager calls to the integrations host: /api/channel-manager/… and
// /api/managing-entity/{id}/channel-manager/….
func route(segments []string) Host {
	at := func(i int) string {
		if i < len(segments) {
			return segments[i]
		}
		return ""
	}
	if at(0) == "api" && (at(1) == "channel-manager" || at(1) == "managing-entity" && at(3) == "channel-manager") {
		return IntegrationsHost
	}
	return APIHost
}

func baseURL(hosts config.Hosts, host Host) (*url.URL, error) {
	raw := map[Host]string{APIHost: hosts.API, IntegrationsHost: hosts.Integrations, IAMHost: hosts.IAM}[host]
	base, err := url.Parse(raw)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, errors.New("there is no usable server for this request")
	}
	return base, nil
}
