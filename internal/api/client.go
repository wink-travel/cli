package api

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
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
	options Options
	// reads may reuse connections. writes use a fresh HTTP/1.1 connection each time, so that
	// net/http never sends one again by itself.
	reads, writes http.RoundTripper

	now    func() time.Time
	sleep  func(context.Context, time.Duration) error
	jitter func() float64
}

// New returns a Client.
func New(options Options) *Client {
	if options.Tokens == nil {
		options.Tokens = NoToken{}
	}
	if options.Timeout <= 0 {
		options.Timeout = DefaultTimeout
	}
	writes := newTransport(options.TLS)
	writes.DisableKeepAlives = true
	writes.ForceAttemptHTTP2 = false
	writes.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	return &Client{
		options: options, reads: newTransport(options.TLS), writes: writes,
		// Jitter only spreads retries out; it needs no secrecy.
		now: time.Now, sleep: sleep, jitter: rand.Float64, //nolint:gosec
	}
}

// newTransport is Go's default, proxy variables included, with a bound on connecting.
func newTransport(tlsConfig *tls.Config) *http.Transport {
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: connectTimeout}).DialContext,
		TLSHandshakeTimeout: connectTimeout,
		ForceAttemptHTTP2:   true,
		// A copy each: turning on HTTP/2 changes the configuration.
		TLSClientConfig: tlsConfig.Clone(),
		// A proxy's refusal comes before anything is sent, so it may always be quoted.
		OnProxyConnectResponse: func(_ context.Context, _ *url.URL, _ *http.Request, response *http.Response) error {
			if response.StatusCode != http.StatusOK {
				return proxyRefused(response.Status)
			}
			return nil
		},
	}
}

// proxyRefused is the status with which a proxy declined to connect.
type proxyRefused string

func (p proxyRefused) Error() string { return "the proxy answered " + string(p) }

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
	attempts  int
	deadline  time.Time
	redactor  *redactor
	trace     tracer
	// secretResponse keeps what the server sends out of the trace and of transport errors.
	secretResponse bool
}

// Do sends a request. The response is returned whenever one arrived, also with an error.
func (c *Client) Do(ctx context.Context, r Request) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, c.options.Timeout)
	defer cancel()
	deadline := c.now().Add(c.options.Timeout)
	request, err := c.prepare(ctx, r)
	if err != nil {
		return nil, err
	}
	request.deadline = deadline
	for {
		response, err := c.exchange(ctx, request)
		switch {
		case response == nil:
			if retryableError(request.method, err) && c.pause(ctx, request, 0) {
				continue
			}
			return nil, c.networkError(ctx, request, err)
		case err != nil && succeeded(response.Status):
			// The server did what was asked, but the answer did not arrive whole.
			if retryableError(request.method, err) && c.pause(ctx, request, 0) {
				continue
			}
			return response, c.incomplete(ctx, request, response.Status, err)
		}
		// Otherwise the status says what happened, also when the body that explains it was cut off.
		if retryableStatus(request.method, response.Status) && c.pause(ctx, request, askedWait(response, c.now())) {
			continue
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

// askedWait is how long the server asked to be left alone, or 0.
func askedWait(response *Response, now time.Time) time.Duration {
	if response.Status != http.StatusTooManyRequests && response.Status != http.StatusServiceUnavailable {
		return 0
	}
	return retryAfter(response.Header, now)
}

// pause waits before another attempt and reports whether to make it. asked is the server's own wait,
// or 0 for the backoff. A wait that would pass the deadline is not started.
func (c *Client) pause(ctx context.Context, r *call, asked time.Duration) bool {
	if r.attempts+1 >= maxAttempts || ctx.Err() != nil {
		return false
	}
	wait := asked
	if wait == 0 {
		wait = backoff(r.attempts, c.jitter())
	}
	if !c.now().Add(wait).Before(r.deadline) {
		r.trace.line("* ", "not waiting %s: it would pass the timeout", wait)
		return false
	}
	r.trace.line("* ", "trying again in %s", wait)
	if c.sleep(ctx, wait) != nil {
		return false
	}
	r.attempts++
	return true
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
	for _, secret := range r.Secrets {
		red.secret(secret)
	}
	red.query(target.RawQuery)
	red.cookies(header)
	for name, values := range header {
		if secretName(name) {
			for _, value := range values {
				red.secret(value)
			}
		}
	}
	request := &call{
		method: method, url: target, host: host, header: header, body: r.Body,
		redactor: red, trace: tracer{w: c.options.Debug, r: red}, secretResponse: r.SecretResponse,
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

// exchange sends the request once and reads the whole answer. When the body is cut off, the status
// and headers that did arrive are returned with the error.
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
	transport := c.writes
	if isRead(r.method) {
		transport = c.reads
	}
	answer, err := transport.RoundTrip(request)
	if err != nil {
		if r.secretResponse {
			err = unquoted(err)
		}
		r.trace.line("* ", "no response after %s: %v", time.Since(started).Round(time.Millisecond), err)
		return nil, err
	}
	body, readErr := io.ReadAll(answer.Body)
	closeErr := answer.Body.Close()
	// Each on its own, so that a plain end of the connection is still recognised.
	if r.secretResponse && readErr != nil {
		readErr = unquoted(readErr)
	}
	if r.secretResponse && closeErr != nil {
		closeErr = unquoted(closeErr)
	}
	// A failed close after a failed read says nothing new.
	err = cmp.Or(readErr, closeErr)
	// Remembered before anything of the answer is shown.
	for _, cookie := range answer.Cookies() {
		r.redactor.ambient(cookie.Value)
	}
	if r.secretResponse {
		r.trace.line("< ", "%d (%s), headers not shown", answer.StatusCode, time.Since(started).Round(time.Millisecond))
	} else {
		r.trace.line("< ", "%s (%s)", answer.Status, time.Since(started).Round(time.Millisecond))
		r.trace.headers("< ", answer.Header)
	}
	if err != nil {
		return &Response{Status: answer.StatusCode, Header: answer.Header}, err
	}
	return &Response{Status: answer.StatusCode, Header: answer.Header, Body: body}, nil
}

// unquoted keeps the failures of the network and of TLS, which say what a person has to fix, and
// drops the others, which may quote what the server sent.
func unquoted(err error) error {
	var operation *net.OpError
	var certificate *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	var timeout net.Error
	var proxy proxyRefused
	switch {
	case errors.As(err, &operation), errors.As(err, &certificate), errors.As(err, &record), errors.As(err, &proxy),
		errors.As(err, &timeout) && timeout.Timeout(),
		errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	// A plain end of the connection; an error that only wraps one may carry more.
	case err == io.EOF || err == io.ErrUnexpectedEOF: //nolint:errorlint
		return err
	}
	return errors.New("the answer could not be read")
}

// next decides what a response means: send again, fail, or done.
func (c *Client) next(ctx context.Context, r *call, response *Response) (again bool, err error) {
	switch {
	case succeeded(response.Status):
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

func succeeded(status int) bool { return status >= 200 && status < 300 }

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
	r.redactor.query(target.RawQuery)
	r.trace.line("* ", "following a redirect to %s", r.redactor.url(target))
	return true, nil
}

func sameServer(a, b *url.URL) bool {
	first, errFirst := config.CanonicalHost(a.Scheme + "://" + a.Host)
	second, errSecond := config.CanonicalHost(b.Scheme + "://" + b.Host)
	return errFirst == nil && errSecond == nil && first == second
}

// incomplete reports a successful status whose body was lost, so that nobody takes the request for
// one that never arrived.
func (c *Client) incomplete(ctx context.Context, r *call, status int, cause error) error {
	detail := fmt.Sprintf("%s answered %d %s, but the response was cut off: %s",
		r.describe(), status, http.StatusText(status), c.reason(ctx, cause, "it was not complete within"))
	return &clierr.Error{Code: clierr.General, Status: status, Title: "Incomplete response", Detail: r.redactor.text(detail)}
}

// describe names the request without its query, which may hold secrets.
func (r *call) describe() string {
	target := &url.URL{Scheme: r.url.Scheme, Host: r.url.Host, Path: r.url.Path, RawPath: r.url.RawPath}
	return r.method + " " + r.redactor.url(target)
}

func (c *Client) reason(ctx context.Context, cause error, late string) string {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return fmt.Sprintf("%s %s", late, c.options.Timeout)
	case errors.Is(ctx.Err(), context.Canceled):
		return "cancelled"
	}
	return cause.Error()
}

// networkError reports that no response arrived. The query is left out, as it may hold secrets.
func (c *Client) networkError(ctx context.Context, r *call, cause error) error {
	detail := fmt.Sprintf("%s: %s", r.describe(), c.reason(ctx, cause, "no response within"))
	return &clierr.Error{Code: clierr.General, Title: "Network error", Detail: strings.TrimSpace(r.redactor.text(detail)), Cause: cause}
}
