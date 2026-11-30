package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

func at(server string, tokens TokenSource) *Client {
	return New(Options{Hosts: config.Hosts{API: server, Integrations: server, IAM: server}, Timeout: 200 * time.Millisecond, Tokens: tokens})
}

// failingTokens fails the way a refresh does that gets no answer.
type failingTokens struct{ err error }

func (f failingTokens) Token(context.Context) (string, error)           { return "", f.err }
func (f failingTokens) Refresh(context.Context, string) (string, error) { return "", f.err }

func TestMayHaveArrived(t *testing.T) {
	dropping := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	t.Cleanup(dropping.Close)
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	write := Request{Method: http.MethodPost, Path: "/x"}

	_, dropped := at(dropping.URL, nil).Do(context.Background(), write)
	if !MayHaveArrived(dropped) || NeverSent(dropped) {
		t.Errorf("a dropped connection: %v", dropped)
	}
	_, refused := at(closed.URL, nil).Do(context.Background(), write)
	if MayHaveArrived(refused) || !NeverSent(refused) {
		t.Errorf("no connection: %v", refused)
	}
	// What failed before this request could be sent says nothing about it.
	_, early := at(dropping.URL, failingTokens{dropped}).Do(context.Background(), write)
	if MayHaveArrived(early) || !NeverSent(early) {
		t.Errorf("a failed refresh: %v", early)
	}
	if clierr.CodeOf(early) != clierr.CodeOf(dropped) || early.Error() != dropped.Error() {
		t.Errorf("the error changed: %v", early)
	}
}
