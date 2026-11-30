package api

import (
	"context"
	"errors"
	"net/http/httptrace"
	"sync/atomic"
)

// unanswered marks the failure of a request that was tried and got no response.
type unanswered struct{ error }

func (u unanswered) Unwrap() error { return u.error }

// unsent marks a failure after which the server certainly did not carry the request out: it was
// never sent, or it was refused and could not be sent again. A login that could not be refreshed is
// such a failure, whatever happened to the requests made for that.
type unsent struct{ error }

func (u unsent) Unwrap() error { return u.error }

// attempt is exchange, saying of a failure without a response whether a connection was ever had.
// Without one nothing was sent, whatever the error says: a TLS handshake that fails or stalls, say.
func (c *Client) attempt(ctx context.Context, r *call) (*Response, error) {
	var connected atomic.Bool
	traced := httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { connected.Store(true) },
	})
	response, err := c.exchange(traced, r)
	if response == nil && err != nil && !connected.Load() {
		err = unsent{err}
	}
	return response, err
}

// MayHaveArrived reports a failure after which the server may have the request, although nothing
// came back: a request that changes data must not simply be sent again.
func MayHaveArrived(err error) bool {
	var lost unanswered
	return errors.As(err, &lost) && !NeverSent(err)
}
