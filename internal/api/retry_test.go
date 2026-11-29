package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// waits replaces the client's clock so that nothing really sleeps.
func waits(c *Client) *[]time.Duration {
	var slept []time.Duration
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return clock }
	c.jitter = func() float64 { return 1 }
	c.sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		clock = clock.Add(d)
		return nil
	}
	return &slept
}

// drop closes the connection without answering, with a reset when asked.
func drop(w http.ResponseWriter, reset bool) {
	connection, _, err := w.(http.Hijacker).Hijack()
	if err != nil {
		panic(err)
	}
	if tcp, ok := connection.(*net.TCPConn); ok && reset {
		_ = tcp.SetLinger(0)
	}
	_ = connection.Close()
}

func status(code int) func(http.ResponseWriter, *http.Request, int) {
	return func(w http.ResponseWriter, _ *http.Request, _ int) { w.WriteHeader(code) }
}

func TestRetryMatrix(t *testing.T) {
	failures := map[string]func(http.ResponseWriter, *http.Request, int){
		"429": status(429), "502": status(502), "503": status(503), "504": status(504), "500": status(500), "404": status(404),
		"reset":  func(w http.ResponseWriter, _ *http.Request, _ int) { drop(w, true) },
		"closed": func(w http.ResponseWriter, _ *http.Request, _ int) { drop(w, false) },
		"half a body": func(w http.ResponseWriter, _ *http.Request, _ int) {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("partial"))
			w.(http.Flusher).Flush()
			drop(w, false)
		},
	}
	reads := []string{"429", "502", "503", "504", "reset", "closed", "half a body"}
	retried := map[string][]string{
		"GET": reads, "HEAD": {"429", "502", "503", "504", "reset", "closed"},
		"PUT": {"429"}, "DELETE": {"429"}, "POST": nil, "PATCH": nil, "OPTIONS": nil,
	}
	for method, names := range retried {
		for name, handler := range failures {
			if method == "HEAD" && name == "half a body" {
				continue
			}
			server := serve(t, handler)
			client := clientFor(server, NoToken{})
			slept := waits(client)
			_, err := do(client, Request{Method: method, Path: "/x", Body: []byte("payload")})
			want := 1
			if slices.Contains(names, name) {
				want = 4
			}
			if err == nil || server.hits() != want || len(*slept) != want-1 {
				t.Errorf("%s %s: %d hits, want %d; slept %v; %v", method, name, server.hits(), want, *slept, err)
			}
			for i := range server.hits() {
				if server.bodys[i] != "payload" {
					t.Errorf("%s %s: attempt %d sent %q", method, name, i, server.bodys[i])
				}
			}
		}
	}
}

func TestARetrySucceeds(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, _ *http.Request, hit int) {
		if hit < 3 {
			w.WriteHeader(503)
		}
	})
	client := clientFor(server, NoToken{})
	slept := waits(client)
	got, err := do(client, Request{Path: "/x"})
	if err != nil || got.Status != 200 || !slices.Equal(*slept, []time.Duration{500 * time.Millisecond, time.Second}) {
		t.Errorf("%v, %v", err, *slept)
	}
}

// A server that cannot be reached got nothing, so every idempotent method may try again.
func TestNoConnectionIsRetried(t *testing.T) {
	server := serve(t, nil)
	server.Close()
	for method, want := range map[string]int{"GET": 3, "HEAD": 3, "PUT": 3, "DELETE": 3, "POST": 0, "PATCH": 0} {
		client := clientFor(server, NoToken{})
		slept := waits(client)
		_, err := do(client, Request{Method: method, Path: "/x"})
		if failure(t, err).Code != clierr.General || len(*slept) != want {
			t.Errorf("%s: slept %v, %v", method, *slept, err)
		}
	}
}

func TestATLSFailureIsNotRetried(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	client := New(Options{Hosts: config.Hosts{API: server.URL}})
	slept := waits(client)
	if _, err := do(client, Request{Path: "/x"}); err == nil || len(*slept) != 0 {
		t.Errorf("%v, %v", err, *slept)
	}
}

func TestRetryable(t *testing.T) {
	timeout := &net.OpError{Op: "dial", Err: &net.DNSError{IsTimeout: true}}
	tests := []struct {
		method string
		err    error
		want   bool
	}{
		{"PUT", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, true},
		{"PUT", &net.OpError{Op: "proxyconnect", Err: syscall.ECONNREFUSED}, true},
		{"PUT", &net.OpError{Op: "read", Err: syscall.ECONNRESET}, false},
		{"GET", &net.OpError{Op: "read", Err: syscall.ECONNRESET}, true},
		{"GET", &net.OpError{Op: "read", Err: syscall.Errno(10054)}, true},
		{"GET", io.ErrUnexpectedEOF, true},
		{"GET", timeout, false},
		{"GET", errors.New("other"), false},
		{"POST", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, false},
	}
	for _, tt := range tests {
		if got := retryableError(tt.method, tt.err); got != tt.want {
			t.Errorf("%s %v = %v", tt.method, tt.err, got)
		}
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for value, want := range map[string]time.Duration{
		"7": 7 * time.Second, now.Add(9 * time.Second).Format(http.TimeFormat): 9 * time.Second,
		"": 0, "soon": 0, "-5": 0, "0": 0, now.Add(-time.Hour).Format(http.TimeFormat): 0,
		"99999999999999999999": 0, "9999999999999": longestRetryAfter,
	} {
		if got := retryAfter(http.Header{"Retry-After": {value}}, now); got != want {
			t.Errorf("%q = %v, want %v", value, got, want)
		}
	}
}

func TestRetryAfterIsHonoured(t *testing.T) {
	tests := []struct {
		status int
		after  string
		slept  []time.Duration
		hits   int
		code   int
	}{
		{429, "7", []time.Duration{7 * time.Second, 7 * time.Second, 7 * time.Second}, 4, clierr.RateLimited},
		{503, "25", []time.Duration{25 * time.Second, 25 * time.Second}, 3, clierr.ServerError},
		{429, "120", nil, 1, clierr.RateLimited},
		{429, "9999999999999", nil, 1, clierr.RateLimited},
		{502, "120", []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second}, 4, clierr.ServerError},
		{429, "garbage", []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second}, 4, clierr.RateLimited},
	}
	for _, tt := range tests {
		server := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
			w.Header().Set("Retry-After", tt.after)
			w.WriteHeader(tt.status)
		})
		client := clientFor(server, NoToken{})
		slept := waits(client)
		got, err := do(client, Request{Path: "/x"})
		if got == nil || failure(t, err).Code != tt.code || server.hits() != tt.hits || !slices.Equal(*slept, tt.slept) {
			t.Errorf("%d %s: %d hits, slept %v, %v", tt.status, tt.after, server.hits(), *slept, err)
		}
	}
}

func TestBackoffDoublesAndCaps(t *testing.T) {
	for retry, want := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 8 * time.Second} {
		if got := backoff(retry, 1); got != want {
			t.Errorf("retry %d = %v, want %v", retry, got, want)
		}
		if got := backoff(retry, 0); got != want/2 {
			t.Errorf("retry %d with no jitter = %v", retry, got)
		}
	}
}

func TestSleepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
	if err := sleep(context.Background(), time.Millisecond); err != nil {
		t.Errorf("%v", err)
	}
}

func TestTimeoutCoversEverything(t *testing.T) {
	release := make(chan struct{})
	hang := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/body" {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("partial"))
			w.(http.Flusher).Flush()
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}
	server := httptest.NewServer(http.HandlerFunc(hang))
	defer server.Close()
	defer close(release)

	for _, path := range []string{"/headers", "/body"} {
		client := New(Options{Hosts: config.Hosts{API: server.URL}, Timeout: 200 * time.Millisecond})
		started := time.Now()
		_, err := do(client, Request{Path: path})
		e := failure(t, err)
		if e.Code != clierr.General || !strings.Contains(e.Detail, "no response within 200ms") || time.Since(started) > time.Second {
			t.Errorf("%s: %v after %v", path, err, time.Since(started))
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	client := New(Options{Hosts: config.Hosts{API: server.URL}})
	if _, err := client.Do(ctx, Request{Path: "/headers"}); err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Errorf("%v", err)
	}

	// A wait is cut short by cancelling too.
	busy := serve(t, status(429))
	waiting := clientFor(busy, NoToken{})
	ctx, cancel = context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	started := time.Now()
	got, err := waiting.Do(ctx, Request{Path: "/x"})
	if got == nil || failure(t, err).Code != clierr.RateLimited || time.Since(started) > 400*time.Millisecond {
		t.Errorf("%v after %v", err, time.Since(started))
	}
}

// net/http replays a request with an Idempotency-Key by itself when a reused connection drops.
func TestWritesAreNeverReplayed(t *testing.T) {
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		for _, header := range []string{"Idempotency-Key", "X-Idempotency-Key"} {
			server := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
				if r.Method != http.MethodGet {
					drop(w, false)
				}
			})
			client := clientFor(server, NoToken{})
			waits(client)
			if _, err := do(client, Request{Path: "/x"}); err != nil {
				t.Fatal(err)
			}
			_, err := do(client, Request{Method: method, Path: "/x", Header: http.Header{header: {strconv.Itoa(1)}}})
			if err == nil || server.hits() != 2 {
				t.Errorf("%s with %s reached the server %d times, %v", method, header, server.hits()-1, err)
			}
		}
	}
}

func TestOnlyReadsUseHTTP2(t *testing.T) {
	protocols := map[string]int{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		protocols[r.Method] = r.ProtoMajor
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	tlsConfig := server.Client().Transport.(*http.Transport).TLSClientConfig
	client := New(Options{Hosts: config.Hosts{API: server.URL}, TLS: tlsConfig})
	for _, method := range []string{"GET", "POST", "GET", "DELETE"} {
		if _, err := do(client, Request{Method: method, Path: "/x"}); err != nil {
			t.Fatalf("%s: %v", method, err)
		}
	}
	if protocols["GET"] != 2 || protocols["POST"] != 1 || protocols["DELETE"] != 1 {
		t.Errorf("%v", protocols)
	}
}
