package api

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"syscall"
	"time"
)

const (
	maxAttempts = 4
	firstWait   = 500 * time.Millisecond
	longestWait = 8 * time.Second
	// longestRetryAfter keeps a silly Retry-After from overflowing; it is far past any deadline.
	longestRetryAfter = 24 * time.Hour
	// windowsConnectionReset is WSAECONNRESET.
	windowsConnectionReset = syscall.Errno(10054)
)

// Only a request that certainly changed nothing, or changes nothing, is sent again. PUT and DELETE
// are idempotent on paper, but some platform ones add to what is stored.
func isRead(method string) bool { return method == http.MethodGet || method == http.MethodHead }

func isIdempotentWrite(method string) bool {
	return method == http.MethodPut || method == http.MethodDelete
}

// retryableStatus reports a status after which method may be sent again.
func retryableStatus(method string, status int) bool {
	switch {
	case isRead(method):
		return slices.Contains([]int{
			http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout,
		}, status)
	case isIdempotentWrite(method):
		// Turned away before any work was done.
		return status == http.StatusTooManyRequests
	default:
		return false
	}
}

func noConnection(err error) bool {
	var operation *net.OpError
	return errors.As(err, &operation) && (operation.Op == "dial" || operation.Op == "proxyconnect")
}

// NeverSent reports a failure after which the server certainly did not carry the request out: it was
// never ready to be sent, there was no connection, a certificate was refused, a proxy would not
// connect, or it was refused and could not be sent again.
func NeverSent(err error) bool {
	var early unsent
	var certificate *tls.CertificateVerificationError
	var proxy proxyRefused
	return errors.As(err, &early) || noConnection(err) || errors.As(err, &certificate) || errors.As(err, &proxy)
}

// retryableError reports a failure to get an answer after which method may be sent again.
func retryableError(method string, err error) bool {
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() || !isRead(method) && !isIdempotentWrite(method) {
		return false
	}
	if noConnection(err) {
		// No connection was made, so the server got nothing.
		return true
	}
	return isRead(method) && (errors.Is(err, syscall.ECONNRESET) || errors.Is(err, windowsConnectionReset) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF))
}

// retryAfter reads the Retry-After header, in seconds or as a date. It is 0 when there is nothing
// usable to wait for.
func retryAfter(header http.Header, now time.Time) time.Duration {
	value := header.Get("Retry-After")
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		return time.Duration(max(0, min(seconds, int64(longestRetryAfter/time.Second)))) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return max(0, min(date.Sub(now), longestRetryAfter))
}

// backoff is the wait before the retry numbered from 0: doubling, with jitter taking it between half
// and all of that.
func backoff(retry int, jitter float64) time.Duration {
	wait := min(firstWait<<retry, longestWait)
	return wait/2 + time.Duration(float64(wait/2)*jitter)
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
