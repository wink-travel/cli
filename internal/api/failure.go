package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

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
	return &clierr.Error{Code: clierr.General, Title: "Network error", Detail: strings.TrimSpace(r.redactor.text(detail)), Cause: unanswered{cause}}
}
