package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/config"
)

func TestSecretResponsesAreNotQuoted(t *testing.T) {
	const code, unknown = "device-code-abc123", "token-not-known-yet"
	server := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("X-Echo", unknown+" "+code)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("x"))
	})
	var trace bytes.Buffer
	client := New(Options{Hosts: config.Hosts{IAM: server.URL}, Debug: &trace})
	got, err := do(client, Request{Method: "POST", Path: "/t", Host: IAMHost, Secrets: []string{code}, SecretResponse: true})
	if err == nil || got.Header.Get("X-Echo") == "" {
		t.Fatalf("%v", err)
	}
	if shown := trace.String(); strings.Contains(shown, unknown) || strings.Contains(shown, code) || !strings.Contains(shown, "< 400") {
		t.Errorf("%s", shown)
	}
	// A malformed answer is not quoted in the error either.
	bad := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		connection, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = connection.Write([]byte("HTTP/1.1 200 OK\r\n" + unknown + " is no header\r\n\r\n"))
		_ = connection.Close()
	})
	trace.Reset()
	client = New(Options{Hosts: config.Hosts{IAM: bad.URL}, Debug: &trace})
	_, err = do(client, Request{Method: "POST", Path: "/t", Host: IAMHost, SecretResponse: true})
	if err == nil || strings.Contains(err.Error()+trace.String(), unknown) {
		t.Errorf("%v\n%s", err, trace.String())
	}
}

func TestUnquotedKeepsNetworkFailures(t *testing.T) {
	for _, kept := range []error{&net.OpError{Op: "dial", Err: errors.New("refused")}, context.Canceled, context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF} {
		if got := unquoted(kept); got != kept { //nolint:errorlint // the very same error is meant
			t.Errorf("%v became %v", kept, got)
		}
	}
	if got := unquoted(errors.New("malformed header: secret")); strings.Contains(got.Error(), "secret") {
		t.Errorf("%v", got)
	}
}

// Someone behind an intercepting proxy has to be able to see why sign-in fails.
func TestASecretRequestStillSaysWhatIsWrongWithTheCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	client := New(Options{Hosts: config.Hosts{IAM: server.URL}})
	_, err := do(client, Request{Method: "POST", Path: "/t", Host: IAMHost, SecretResponse: true})
	if err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Errorf("%v", err)
	}
}

func TestACutOffSecretBodyIsNotQuoted(t *testing.T) {
	const leaked = "trailer-secret-abc"
	server := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		connection, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = connection.Write([]byte("HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n" + leaked + "\r\n\r\n"))
		_ = connection.Close()
	})
	var trace bytes.Buffer
	client := New(Options{Hosts: config.Hosts{IAM: server.URL}, Debug: &trace})
	_, err := do(client, Request{Method: "POST", Path: "/t", Host: IAMHost, SecretResponse: true})
	if err == nil || strings.Contains(err.Error()+trace.String(), leaked) {
		t.Errorf("%v", err)
	}
}

func TestASecretRequestStillSaysThatAProxyRefused(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusProxyAuthRequired)
	}))
	defer proxy.Close()
	address, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := New(Options{Hosts: config.Hosts{IAM: "https://sign-in.test"}})
	transport, ok := client.writes.(*http.Transport)
	if !ok {
		t.Fatal("not a transport")
	}
	transport.Proxy = http.ProxyURL(address)
	_, err = do(client, Request{Method: "POST", Path: "/t", Host: IAMHost, SecretResponse: true})
	if err == nil || !strings.Contains(err.Error(), "Proxy Authentication Required") {
		t.Errorf("%v", err)
	}
}

func TestACutOffSecretBodyStillSaysSo(t *testing.T) {
	server := serve(t, cutOff(200))
	client := clientFor(server, nil)
	_, err := do(client, Request{Method: "POST", Path: "/t", SecretResponse: true})
	if err == nil || !strings.Contains(err.Error(), "unexpected EOF") {
		t.Errorf("%v", err)
	}
}
