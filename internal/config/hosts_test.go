package config

import (
	"strings"
	"testing"
)

func TestPresets(t *testing.T) {
	want := map[string]Hosts{
		"prod":    {"https://api.wink.travel", "https://integrations.wink.travel", "https://iam.wink.travel"},
		"staging": {"https://staging-api.wink.travel", "https://staging-integrations.wink.travel", "https://staging-iam.wink.travel"},
		"local":   {"https://dev-api.wink.travel:8443", "https://dev-integrations.wink.travel:8445", "https://dev-iam.wink.travel:9000"},
	}
	for env, hosts := range want {
		if got := Preset(env); got != hosts {
			t.Errorf("%s = %+v", env, got)
		}
		for _, host := range []string{hosts.API, hosts.Integrations, hosts.IAM} {
			if got, err := CanonicalHost(host); err != nil || got != host {
				t.Errorf("preset %q is not canonical: %q, %v", host, got, err)
			}
		}
	}
}

func TestCanonicalHost(t *testing.T) {
	same := map[string]string{
		"HTTPS://API.wink.travel:443/": "https://api.wink.travel",
		"https://api.wink.travel:0443": "https://api.wink.travel",
		"https://example.test:8443":    "https://example.test:8443",
		"http://LOCALHOST:80/":         "http://localhost",
		"http://127.0.0.1:9000":        "http://127.0.0.1:9000",
		"http://[::1]:9000":            "http://[::1]:9000",
		"https://[::1]":                "https://[::1]",
	}
	for raw, want := range same {
		if got, err := CanonicalHost(raw); err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", raw, got, err, want)
		}
	}
	// Look-alikes stay different from the preset, or are refused.
	if got, _ := CanonicalHost("https://api.wink.travel.evil.test"); got == Preset("prod").API {
		t.Error("a look-alike name matched the preset")
	}
	for _, bad := range []string{
		"", "api.wink.travel", "https://", "https://:443", "ftp://example.test",
		"https://api.wink.travel@evil.test", "https://user:secret@example.test",
		"https://example.test/api", "https://example.test?q=1", "https://example.test?", "https://example.test#f",
		"https://example.test#", "https://example.test:0", "https://example.test:99999", "https://example.test:",
		"https://example.test.", "https://ex ample.test", "https://exämple.test", "https://ex%41mple.test",
		"https://a_b..test", "http://example.test", "http://127.0.0.1.evil.test", "http://localhost.evil.test",
		"https://[fe80::1%25en0]", "https:example.test", " https://example.test", "https://example.test\n",
	} {
		got, err := CanonicalHost(bad)
		if err == nil {
			t.Errorf("%q accepted as %q", bad, got)
			continue
		}
		wantUsage(t, err, "https://host")
	}
}

func TestHostErrorsDoNotRepeatAPassword(t *testing.T) {
	_, err := CanonicalHost("https://user:hunter2@example.test")
	wantUsage(t, err)
	if got := err.Error(); strings.Contains(got, "hunter2") {
		t.Errorf("the error repeats the password: %q", got)
	}
}
