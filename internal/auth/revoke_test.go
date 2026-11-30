package auth

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/config"
)

func TestRevoke(t *testing.T) {
	s, client := fake(t, reply{200, ""})
	if err := Revoke(context.Background(), client, oldRefresh); err != nil {
		t.Fatal(err)
	}
	form := s.forms[0]
	if s.paths[0] != "POST /oauth2/revoke" || len(form) != 3 || form["token"] != oldRefresh ||
		form["token_type_hint"] != "refresh_token" || form["client_id"] != "wink-cli" || s.headers[0].Get("Authorization") != "" {
		t.Errorf("%v %v", s.paths, form)
	}
}

// revoking asks a server that answers with handler, and returns what went wrong and the trace.
func revoking(t *testing.T, handler http.HandlerFunc) (error, string, []string) {
	t.Helper()
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	var trace bytes.Buffer
	client := api.New(api.Options{Hosts: config.Hosts{API: server.URL, Integrations: server.URL, IAM: server.URL}, Debug: &trace})
	err := Revoke(context.Background(), client, oldRefresh)
	return err, trace.String(), asked
}

func TestRevokeRefused(t *testing.T) {
	echo := `{"error":"invalid_client","error_description":"` + oldRefresh + `","detail":"` + oldRefresh + `"}`
	tests := []struct {
		name   string
		status int
		body   string
		part   string
	}{
		{"oauth error", 401, echo, "the sign-in server refused: invalid_client"},
		{"token as the error", 400, `{"error":"` + oldRefresh + `"}`, "refused"},
		{"bare 400", 400, "no", ""},
		{"html", 403, "<html>" + oldRefresh + "</html>", ""},
		{"another success", 204, "", "the sign-in server answered 204"},
		{"accepted", 202, echo, "202"},
		{"server error", 500, echo, ""},
		{"unavailable", 503, "", ""},
		{"redirect to a sign-in page", 302, "", "redirect"},
	}
	for _, tt := range tests {
		err, trace, asked := revoking(t, func(w http.ResponseWriter, _ *http.Request) {
			if tt.status == http.StatusFound {
				w.Header().Set("Location", "/login")
			}
			w.WriteHeader(tt.status)
			_, _ = io.WriteString(w, tt.body)
		})
		if err == nil || !strings.Contains(err.Error(), tt.part) || strings.Contains(err.Error(), oldRefresh) ||
			strings.Contains(trace, oldRefresh) || trace == "" {
			t.Errorf("%s: %v\n%s", tt.name, err, trace)
		}
		if !slices.Equal(asked, []string{"POST /oauth2/revoke"}) {
			t.Errorf("%s: asked %v", tt.name, asked)
		}
	}
}

func TestRevokeUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	client := api.New(api.Options{Hosts: config.Hosts{API: server.URL, Integrations: server.URL, IAM: server.URL}})
	if err := Revoke(context.Background(), client, oldRefresh); err == nil || strings.Contains(err.Error(), oldRefresh) {
		t.Errorf("%v", err)
	}
}
