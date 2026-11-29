package api

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"testing"
)

func TestNeverSent(t *testing.T) {
	for _, err := range []error{
		&net.OpError{Op: "dial", Err: errors.New("x")}, &net.OpError{Op: "proxyconnect", Err: errors.New("x")},
		&tls.CertificateVerificationError{Err: errors.New("x")}, proxyRefused("407"),
	} {
		if !NeverSent(err) {
			t.Errorf("%T %v", err, err)
		}
	}
	for _, err := range []error{&net.OpError{Op: "read", Err: errors.New("x")}, io.EOF, errors.New("x"), nil} {
		if NeverSent(err) {
			t.Errorf("%v", err)
		}
	}
	// The error a person is shown carries what happened.
	server := serve(t, nil)
	server.Close()
	_, err := do(clientFor(server, nil), Request{Method: "POST", Path: "/x"})
	if !NeverSent(err) {
		t.Errorf("%v", err)
	}
}
