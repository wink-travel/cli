package api

import (
	"net/url"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

var testHosts = config.Hosts{API: "https://api.test", Integrations: "https://int.test:8445", IAM: "https://iam.test"}

func TestResolveURLRoutes(t *testing.T) {
	tests := []struct {
		host Host
		path string
		want Host
		url  string
	}{
		{AutoHost, "/api/profile", APIHost, "https://api.test/api/profile"},
		{AutoHost, "/", APIHost, "https://api.test/"},
		{AutoHost, "/api/channel-manager/ping", IntegrationsHost, "https://int.test:8445/api/channel-manager/ping"},
		{AutoHost, "/api/channel-manager", IntegrationsHost, "https://int.test:8445/api/channel-manager"},
		{AutoHost, "/api/managing-entity/abc/channel-manager/ping", IntegrationsHost, "https://int.test:8445/api/managing-entity/abc/channel-manager/ping"},
		{AutoHost, "/api/managing-entity/abc/channel-manager", IntegrationsHost, "https://int.test:8445/api/managing-entity/abc/channel-manager"},
		{AutoHost, "/api/channel-managers/x", APIHost, "https://api.test/api/channel-managers/x"},
		{AutoHost, "/api/x/channel-manager", APIHost, "https://api.test/api/x/channel-manager"},
		{AutoHost, "/api/managing-entity/channel-manager", APIHost, "https://api.test/api/managing-entity/channel-manager"},
		{AutoHost, "/channel-manager", APIHost, "https://api.test/channel-manager"},
		{APIHost, "/api/channel-manager/ping", APIHost, "https://api.test/api/channel-manager/ping"},
		{IntegrationsHost, "/api/profile", IntegrationsHost, "https://int.test:8445/api/profile"},
		{IAMHost, "/oauth2/token", IAMHost, "https://iam.test/oauth2/token"},
	}
	for _, tt := range tests {
		got, host, err := resolveURL(testHosts, tt.host, tt.path, nil)
		if err != nil || host != tt.want || got.String() != tt.url {
			t.Errorf("%v %q: %v, %v, %v", tt.host, tt.path, got, host, err)
		}
	}
}

func TestResolveURLRefuses(t *testing.T) {
	for _, path := range []string{
		"", "api/x", "//evil.test/x", "https://evil.test/x", "/a/../b", "/a/./b", "/..", "/a/%2e%2E/b", "/a/%2e/b",
		"/a%2f..%2fb", "/a%2Fb", "/a%5cb", "/\\evil.test", "/a?b=1", "/a#f", "/a b", "/a\nb", "/a\x00", "/a%zz",
	} {
		got, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err == nil || clierr.CodeOf(err) != clierr.Usage {
			t.Errorf("%q accepted as %v (%v)", path, got, err)
		}
	}
}

// Nothing in a path can change which server is asked.
func TestResolveURLStaysOnItsHost(t *testing.T) {
	for _, path := range []string{"/@evil.test", "/:80@evil.test/x", "/a//b", "/%40evil.test", "/..a/b"} {
		got, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err != nil || got.Host != "api.test" || got.Scheme != "https" || got.User != nil || got.EscapedPath() != path {
			t.Errorf("%q: %v, %v", path, got, err)
		}
	}
}

func TestResolveURLKeepsEscapes(t *testing.T) {
	got, _, err := resolveURL(testHosts, AutoHost, "/a%20b/c%3Ad%3F", url.Values{"q": {"x&y=z"}, "page": {"1"}})
	if err != nil || got.String() != "https://api.test/a%20b/c%3Ad%3F?page=1&q=x%26y%3Dz" {
		t.Errorf("%v, %v", got, err)
	}
}

func TestResolveURLRejectsAnUnknownHost(t *testing.T) {
	if _, _, err := resolveURL(testHosts, Host(99), "/", nil); err == nil {
		t.Error("accepted")
	}
	if _, _, err := resolveURL(config.Hosts{}, APIHost, "/", nil); err == nil {
		t.Error("accepted an empty host")
	}
}
