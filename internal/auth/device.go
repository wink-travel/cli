package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/output"
)

const (
	clientID        = "wink-cli"
	authorizePath   = "/oauth2/device_authorization"
	formType        = "application/x-www-form-urlencoded"
	defaultInterval = 5 * time.Second
	longestInterval = time.Minute
	longestExpiry   = 30 * time.Minute
)

// Doer sends a request to the platform.
type Doer interface {
	Do(context.Context, api.Request) (*api.Response, error)
}

// Code is the server's answer to a device that wants to sign in.
type Code struct {
	DeviceCode              credential.Secret
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	Interval, ExpiresIn     time.Duration
}

// post sends a form to the sign-in server, which is never given the token.
func post(ctx context.Context, c Doer, path string, form url.Values, secrets ...string) (*api.Response, error) {
	return c.Do(ctx, api.Request{
		// The answers hold the device code or the tokens.
		Secrets:        secrets,
		SecretResponse: true,
		Method:         http.MethodPost,
		Path:           path,
		Host:           api.IAMHost,
		Header:         http.Header{"Content-Type": {formType}},
		Body:           []byte(form.Encode()),
	})
}

// oauthError is the error answer of RFC 6749.
type oauthError struct {
	Name        string `json:"error"`
	Description string `json:"error_description"`
}

// oauthErrorOf returns the OAuth error of a response, if it holds one.
func oauthErrorOf(response *api.Response) (oauthError, bool) {
	var answer oauthError
	if response == nil || response.Status < http.StatusBadRequest || json.Unmarshal(response.Body, &answer) != nil {
		return oauthError{}, false
	}
	return answer, answer.Name != ""
}

func (e oauthError) failure(code int) error {
	detail := "the sign-in server refused: " + e.Name
	if e.Description != "" {
		detail += ": " + e.Description
	}
	return &clierr.Error{Code: code, Title: "Login failed", Detail: output.Sanitize(detail)}
}

func badAnswer(why string) error {
	return &clierr.Error{Code: clierr.General, Title: "Login failed", Detail: "the sign-in server sent an answer wink cannot use: " + why}
}

// failedByServer reports a status that says that the server is limiting or failing, not refusing the request.
func failedByServer(status int) bool {
	return status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}

// RequestCode asks the sign-in server at iam for a device code.
func RequestCode(ctx context.Context, c Doer, iam string, scopes []string) (Code, error) {
	response, err := post(ctx, c, authorizePath, url.Values{"client_id": {clientID}, "scope": {strings.Join(scopes, " ")}})
	// A rate limit or a failure of the server keeps the exit code that the HTTP client gave it, whatever
	// the body says.
	if refused, ok := oauthErrorOf(response); ok && !failedByServer(response.Status) {
		return Code{}, refused.failure(clierr.General)
	}
	if err != nil {
		return Code{}, err
	}
	var answer struct {
		DeviceCode              string  `json:"device_code"`
		UserCode                string  `json:"user_code"`
		VerificationURI         string  `json:"verification_uri"`
		VerificationURIComplete string  `json:"verification_uri_complete"`
		ExpiresIn               float64 `json:"expires_in"`
		Interval                float64 `json:"interval"`
	}
	if json.Unmarshal(response.Body, &answer) != nil {
		return Code{}, badAnswer("it is not the expected JSON")
	}
	if answer.DeviceCode == "" || !plain(answer.UserCode) {
		return Code{}, badAnswer("a code is missing or unreadable")
	}
	for _, address := range []string{answer.VerificationURI, answer.VerificationURIComplete} {
		if !sameServer(address, iam) {
			return Code{}, badAnswer("the verification address is not on the sign-in server")
		}
	}
	expiresIn := seconds(answer.ExpiresIn, longestExpiry)
	if expiresIn <= 0 {
		return Code{}, badAnswer("it does not say how long the code lasts")
	}
	interval := seconds(answer.Interval, longestInterval)
	if interval <= 0 {
		interval = defaultInterval
	}
	return Code{
		DeviceCode: credential.Secret(answer.DeviceCode), UserCode: answer.UserCode,
		VerificationURI: answer.VerificationURI, VerificationURIComplete: answer.VerificationURIComplete,
		Interval: interval, ExpiresIn: expiresIn,
	}, nil
}

// seconds turns a number the server sent into a duration of at most longest.
func seconds(n float64, longest time.Duration) time.Duration {
	if n >= longest.Seconds() {
		return longest
	}
	if n < 1 {
		return 0
	}
	return time.Duration(n) * time.Second
}

// plain reports text that can be shown as it is.
func plain(s string) bool { return s != "" && output.Sanitize(s) == s }

// sameServer reports a web address on the server iam, so that a bad answer cannot send a person
// anywhere else.
func sameServer(address, iam string) bool {
	if !plain(address) || strings.ContainsAny(address, " \\") {
		return false
	}
	u, err := url.Parse(address)
	if err != nil || u.User != nil || u.Opaque != "" {
		return false
	}
	got, errGot := config.CanonicalHost(u.Scheme + "://" + u.Host)
	want, errWant := config.CanonicalHost(iam)
	return errors.Join(errGot, errWant) == nil && got == want
}
