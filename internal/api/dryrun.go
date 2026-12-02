package api

import (
	"net/http"
	"net/url"
	"slices"
)

// WouldSend is the error that Do returns, in a dry run, in place of sending: the request as it would
// have been sent. Secrets in it are blanked, and the login's token is never asked for.
type WouldSend struct {
	Method string
	// URL is the whole URL. The values of query parameters named like a secret are blanked.
	URL string
	// Header is what a real request has, and its secret values are "[redacted]".
	Header http.Header
	// Body is as it was given.
	Body []byte
}

// Error says that nothing was sent.
func (*WouldSend) Error() string { return "dry run: nothing was sent" }

// bearerPlaceholder stands where the login's token would go.
const bearerPlaceholder = "Bearer " + redacted

// wouldSend is what a call would send.
func (r *call) wouldSend() *WouldSend {
	shown := http.Header{}
	for name, values := range r.header {
		shown[name] = []string{r.redactor.header(name, values)}
	}
	if r.placeholder {
		shown.Set("Authorization", bearerPlaceholder)
	}
	// Only a credential that the caller put in the path is blanked there: the host stays as it is, and so
	// does a word that merely equals the value of a secret query parameter (the query itself is
	// blanked), since "?keyword=extranet" must not turn a path into "/api/[redacted]/x".
	path := &redactor{}
	for _, credential := range r.credentials {
		path.secret(credential)
	}
	target := url.URL{Scheme: r.url.Scheme, Host: r.url.Host, Path: r.url.Path, RawPath: r.url.RawPath}
	shownPath := path.text(target.EscapedPath())
	query := r.redactor.shownQuery(r.url.RawQuery)
	address := target.Scheme + "://" + target.Host + shownPath
	if query != "" {
		address += "?" + query
	}
	return &WouldSend{Method: r.method, URL: address, Header: shown, Body: slices.Clone(r.body)}
}
