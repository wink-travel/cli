package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

const (
	// DefaultTimeout is the time allowed for one request, with all its attempts and waits.
	DefaultTimeout = 60 * time.Second
	connectTimeout = 10 * time.Second
	maxRedirects   = 5
)

// Options configure a Client.
type Options struct {
	Hosts   config.Hosts
	Version string
	// Tokens defaults to NoToken.
	Tokens TokenSource
	// Timeout defaults to DefaultTimeout.
	Timeout time.Duration
	// Debug, when set, receives a trace of each request.
	Debug io.Writer
	// TLS is nil outside tests.
	TLS *tls.Config
}

// Client sends requests to the platform. It keeps no cookies and follows only the redirects it
// allows itself.
type Client struct {
	options   Options
	transport http.RoundTripper
}

// New returns a Client.
func New(options Options) *Client {
	if options.Tokens == nil {
		options.Tokens = NoToken{}
	}
	if options.Timeout <= 0 {
		options.Timeout = DefaultTimeout
	}
	return &Client{options: options, transport: newTransport(options.TLS)}
}

// newTransport is Go's default, proxy variables included, with a bound on connecting.
func newTransport(tlsConfig *tls.Config) *http.Transport {
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: connectTimeout}).DialContext,
		TLSHandshakeTimeout: connectTimeout,
		ForceAttemptHTTP2:   true,
		TLSClientConfig:     tlsConfig,
	}
}

// call is one request in progress.
type call struct {
	method    string
	url       *url.URL
	host      Host
	header    http.Header
	body      []byte
	token     string // the token taken from the source, if one is attached
	refreshed bool
	redirects int
	redactor  *redactor
	trace     tracer
}

// Do sends a request. The response is returned whenever one arrived, also with an error.
func (c *Client) Do(ctx context.Context, r Request) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, c.options.Timeout)
	defer cancel()
	request, err := c.prepare(ctx, r)
	if err != nil {
		return nil, err
	}
	for {
		response, err := c.exchange(ctx, request)
		if err != nil {
			return nil, c.networkError(ctx, request, err)
		}
		again, err := c.next(ctx, request, response)
		if err != nil {
			return response, err
		}
		if !again {
			return response, nil
		}
	}
}

func (c *Client) prepare(ctx context.Context, r Request) (*call, error) {
	method := r.Method
	if method == "" {
		method = http.MethodGet
	}
	if !isToken(method) {
		return nil, clierr.Usagef("invalid method %q", method)
	}
	header, err := headers(r, c.options.Version)
	if err != nil {
		return nil, err
	}
	target, host, err := resolveURL(c.options.Hosts, r.Host, r.Path, r.Query)
	if err != nil {
		return nil, err
	}
	red := &redactor{}
	for name, values := range header {
		if secretName(name) {
			for _, value := range values {
				red.secret(value)
			}
		}
	}
	request := &call{
		method: method, url: target, host: host, header: header, body: r.Body,
		redactor: red, trace: tracer{w: c.options.Debug, r: red},
	}
	// The sign-in server never gets the token, and a caller's own credential is left as it is.
	if host == IAMHost || header.Get("Authorization") != "" {
		return request, nil
	}
	token, err := c.options.Tokens.Token(ctx)
	if err != nil || token == "" {
		return request, err
	}
	return request, request.authorize(token)
}

func (r *call) authorize(token string) error {
	r.redactor.secret(token)
	if !isHeaderValue(token) {
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Unusable token", Detail: "the token holds a control character"}
	}
	r.token = token
	r.header.Set("Authorization", "Bearer "+token)
	return nil
}

// exchange sends the request once and reads the whole answer.
func (c *Client) exchange(ctx context.Context, r *call) (*Response, error) {
	request, err := http.NewRequestWithContext(ctx, r.method, r.url.String(), bytes.NewReader(r.body))
	if err != nil {
		return nil, err
	}
	request.Header = r.header.Clone()
	r.trace.line("> ", "%s %s", r.method, r.redactor.url(r.url))
	r.trace.headers("> ", request.Header)
	started := time.Now()
	// RoundTrip rather than http.Client: no cookies, and no redirect is looked at but by next.
	answer, err := c.transport.RoundTrip(request)
	if err != nil {
		r.trace.line("* ", "no response after %s: %v", time.Since(started).Round(time.Millisecond), err)
		return nil, err
	}
	body, err := io.ReadAll(answer.Body)
	err = errors.Join(err, answer.Body.Close())
	r.trace.line("< ", "%s (%s)", answer.Status, time.Since(started).Round(time.Millisecond))
	r.trace.headers("< ", answer.Header)
	if err != nil {
		return nil, err
	}
	return &Response{Status: answer.StatusCode, Header: answer.Header, Body: body}, nil
}

// next decides what a response means: send again, fail, or done.
func (c *Client) next(ctx context.Context, r *call, response *Response) (again bool, err error) {
	switch {
	case response.Status >= 200 && response.Status < 300:
		return false, nil
	case isRedirect(response):
		return r.follow(response.Header.Get("Location"), response.Status)
	case response.Status == http.StatusUnauthorized && r.token != "" && !r.refreshed:
		r.refreshed = true
		token, err := c.options.Tokens.Refresh(ctx, r.token)
		if err != nil {
			return false, err
		}
		if token != "" && token != r.token {
			r.trace.line("* ", "the token was rejected: sending again with a new one")
			return true, r.authorize(token)
		}
	}
	return false, problemError(response, r.redactor)
}

func isRedirect(response *Response) bool {
	redirects := []int{
		http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect,
	}
	return slices.Contains(redirects, response.Status) && response.Header.Get("Location") != ""
}

// follow moves r to location when that is allowed: reading only, and only on the same server, so
// that credentials never travel anywhere else.
func (r *call) follow(location string, status int) (bool, error) {
	refuse := func(why string) (bool, error) {
		return false, &clierr.Error{Code: clierr.General, Status: status, Title: "Redirect not followed", Detail: why}
	}
	reference, err := url.Parse(location)
	if err != nil {
		return refuse("the server redirected to an address that cannot be read")
	}
	target := r.url.ResolveReference(reference)
	shown := r.redactor.url(&url.URL{Scheme: target.Scheme, Host: target.Host, Path: target.Path, RawPath: target.RawPath})
	switch {
	case r.method != http.MethodGet && r.method != http.MethodHead:
		return refuse(fmt.Sprintf("the server redirected a %s to %s", r.method, shown))
	case target.User != nil || !sameServer(r.url, target):
		return refuse(fmt.Sprintf("the server redirected to another server: %s", shown))
	case r.redirects >= maxRedirects:
		return refuse(fmt.Sprintf("too many redirects, the last to %s", shown))
	}
	r.redirects++
	r.url = target
	r.trace.line("* ", "following a redirect to %s", r.redactor.url(target))
	return true, nil
}

func sameServer(a, b *url.URL) bool {
	first, errFirst := config.CanonicalHost(a.Scheme + "://" + a.Host)
	second, errSecond := config.CanonicalHost(b.Scheme + "://" + b.Host)
	return errFirst == nil && errSecond == nil && first == second
}

// networkError reports that no response arrived. The query is left out, as it may hold secrets.
func (c *Client) networkError(ctx context.Context, r *call, cause error) error {
	why := cause.Error()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		why = fmt.Sprintf("no response within %s", c.options.Timeout)
	case errors.Is(ctx.Err(), context.Canceled):
		why = "cancelled"
	}
	detail := fmt.Sprintf("%s %s://%s%s: %s", r.method, r.url.Scheme, r.url.Host, r.url.EscapedPath(), why)
	return &clierr.Error{Code: clierr.General, Title: "Network error", Detail: strings.TrimSpace(r.redactor.text(detail))}
}
