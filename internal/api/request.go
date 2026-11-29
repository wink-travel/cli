package api

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

const (
	winkVersion = "2.0"
	jsonType    = "application/json"
)

// Request is one call to the platform.
type Request struct {
	// Method is GET when empty.
	Method string
	// Path is the escaped path, starting with a single "/".
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
	Host   Host
	// Secrets are values in the request, such as a code in its body, never to be shown.
	Secrets []string
	// SecretResponse marks an answer that carries secrets wink cannot know beforehand: only its
	// status is traced, and nothing a server sent is quoted in a transport error.
	SecretResponse bool
}

// Response is what a server answered.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// isToken reports whether s may be a method or a header name (RFC 9110, "token").
func isToken(s string) bool {
	const punctuation = "!#$%&'*+-.^_`|~"
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		letterOrDigit := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		return !letterOrDigit && !strings.ContainsRune(punctuation, r)
	})
}

func isHeaderValue(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r < ' ' && r != '\t' || r == 0x7f })
}

// headers returns the headers to send: the defaults, replaced by the caller's.
func headers(r Request, version string) (http.Header, error) {
	header := http.Header{
		"Accept":       {jsonType},
		"Wink-Version": {winkVersion},
		"User-Agent":   {fmt.Sprintf("wink-cli/%s (%s/%s)", version, runtime.GOOS, runtime.GOARCH)},
	}
	if len(r.Body) > 0 {
		header.Set("Content-Type", jsonType)
	}
	replaced := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(r.Header)) {
		key := http.CanonicalHeaderKey(name)
		if !isToken(name) || key == "Host" {
			return nil, clierr.Usagef("header %q cannot be set", name)
		}
		if !replaced[key] {
			header.Del(key)
			replaced[key] = true
		}
		for _, value := range r.Header[name] {
			if !isHeaderValue(value) {
				return nil, clierr.Usagef("header %q holds a control character", name)
			}
			header.Add(key, value)
		}
	}
	return header, nil
}
