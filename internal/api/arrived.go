package api

import "errors"

// unanswered marks the failure of a request that was tried and got no response.
type unanswered struct{ error }

func (u unanswered) Unwrap() error { return u.error }

// unsent marks a failure from before there was anything to send, such as a login that could not be
// refreshed, whatever happened to the requests made for that.
type unsent struct{ error }

func (u unsent) Unwrap() error { return u.error }

// MayHaveArrived reports a failure after which the server may have the request, although nothing
// came back: a request that changes data must not simply be sent again.
func MayHaveArrived(err error) bool {
	var lost unanswered
	return errors.As(err, &lost) && !NeverSent(err)
}
