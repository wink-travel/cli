package config

import (
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

// wantUsage checks that err is a usage error whose message holds every part.
func wantUsage(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil || clierr.CodeOf(err) != clierr.Usage {
		t.Fatalf("err = %v, want a usage error", err)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("%q does not mention %q", err, part)
		}
	}
}

func TestKeys(t *testing.T) {
	want := []string{"env", "account", "output", "api_host", "integrations_host", "iam_host"}
	if got := Keys(); !slices.Equal(got, want) {
		t.Errorf("Keys() = %v", got)
	}
}

func TestWithValidatesEveryKey(t *testing.T) {
	tests := []struct {
		key, value, want string
		bad              []string
	}{
		{"env", "staging", "staging", []string{"Prod", "dev", " prod"}},
		{"account", "3f0c-9", "3f0c-9", []string{"a b", "a\tb", "a\nb", "a\x1b", "a\u202eb", "a\u00a0b"}},
		{"output", "table", "table", []string{"xml", "JSON"}},
		{"api_host", "HTTPS://Example.test:443/", "https://example.test", []string{"example.test"}},
		{"integrations_host", "https://example.test:8445", "https://example.test:8445", []string{"ftp://example.test"}},
		{"iam_host", "http://localhost:9000", "http://localhost:9000", []string{"http://example.test"}},
	}
	for _, tt := range tests {
		original := Profile{ID: "id"}
		set, err := original.With(tt.key, tt.value)
		if err != nil {
			t.Fatalf("%s: %v", tt.key, err)
		}
		if got, _ := set.Value(tt.key); got != tt.want || set.ID != "id" {
			t.Errorf("%s = %q, want %q", tt.key, got, tt.want)
		}
		if original != (Profile{ID: "id"}) {
			t.Errorf("%s: With changed its receiver", tt.key)
		}
		unset, err := set.With(tt.key, "")
		if err != nil || unset != original {
			t.Errorf("%s: unset = %+v, %v", tt.key, unset, err)
		}
		for _, bad := range tt.bad {
			_, err := original.With(tt.key, bad)
			wantUsage(t, err)
		}
	}
}

func TestBadValuesListTheValidOnes(t *testing.T) {
	_, err := Profile{}.With("env", "dev")
	wantUsage(t, err, "prod", "staging", "local")
	_, err = Profile{}.With("output", "xml")
	wantUsage(t, err, "json", "yaml", "table", "text")
}

func TestUnknownKeyListsKeys(t *testing.T) {
	_, err := Profile{}.With("id", "x")
	wantUsage(t, err, Keys()...)
	_, err = Profile{}.Value("nope")
	wantUsage(t, err, Keys()...)
}

func TestValidateName(t *testing.T) {
	for _, good := range []string{"a", "default", "staging-2", strings.Repeat("a", 63)} {
		if err := ValidateName(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
	for _, bad := range []string{"", "A", "2a", "-a", "a_b", "a b", "a/b", "a\n", strings.Repeat("a", 64)} {
		wantUsage(t, ValidateName(bad))
	}
}
