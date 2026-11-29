// Package clierr defines the errors and exit codes of the wink command line.
package clierr

import (
	"errors"
	"fmt"
	"net/http"
)

// Exit codes. Scripts and agents branch on them, so their meaning never changes.
const (
	OK = iota
	General
	Usage
	AuthRequired
	Forbidden
	NotFound
	RateLimited
	ServerError
)

// Meaning describes one exit code.
type Meaning struct {
	Code    int
	Meaning string
}

// Codes lists every exit code in order.
func Codes() []Meaning {
	return []Meaning{
		{OK, "success"},
		{General, "general error"},
		{Usage, "usage or validation error"},
		{AuthRequired, "authentication required (log in again)"},
		{Forbidden, "forbidden: not a member of that account, or a missing scope"},
		{NotFound, "not found"},
		{RateLimited, "rate limited"},
		{ServerError, "server error"},
	}
}

// Error is a failure with the exit code it produces. Status is the HTTP status, or 0.
type Error struct {
	Code   int
	Status int
	Title  string
	Detail string
	// Reason is the platform's machine-readable code, and RequestID identifies the request there.
	Reason    string
	RequestID string
	// Fields maps each failing request field to what is wrong with it.
	Fields map[string]string
	// Cause is the failure underneath, for code that must know more than the message says.
	Cause error
}

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Cause }

func (e *Error) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	return e.Title
}

// UsageTitle is the title of every usage error.
const UsageTitle = "Usage error"

// Usagef returns a usage or validation error.
func Usagef(format string, a ...any) error {
	return &Error{Code: Usage, Title: UsageTitle, Detail: fmt.Sprintf(format, a...)}
}

// FromStatus returns the error for an unsuccessful HTTP response.
func FromStatus(status int, title, detail string) *Error {
	return &Error{Code: codeForStatus(status), Status: status, Title: title, Detail: detail}
}

func codeForStatus(status int) int {
	switch {
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity:
		return Usage
	case status == http.StatusUnauthorized:
		return AuthRequired
	case status == http.StatusForbidden:
		return Forbidden
	case status == http.StatusNotFound:
		return NotFound
	case status == http.StatusTooManyRequests:
		return RateLimited
	case status >= http.StatusInternalServerError:
		return ServerError
	default:
		return General
	}
}

// CodeOf returns the exit code for err.
func CodeOf(err error) int {
	if err == nil {
		return OK
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return General
}
