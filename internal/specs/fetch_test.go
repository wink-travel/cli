package specs

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// site is a fake of the download address. answer, when it handles a group, replaces its spec.
type site struct {
	*httptest.Server
	asked  []string
	answer func(group string, w http.ResponseWriter) bool
}

func specFor(version, group string) string {
	return document(version, `"/`+group+`":{"get":{"operationId":"show-`+group+`"}}`)
}

func newSite(t *testing.T) *site {
	t.Helper()
	realPause := pause
	t.Cleanup(func() { pause = realPause })
	pause = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
	s := &site{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		group := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/d/"), ".json")
		s.asked = append(s.asked, group)
		if s.answer != nil && s.answer(group, w) {
			return
		}
		day := slices.Index(Groups, group) + 1
		w.Header().Set("Last-Modified", time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC).Format(http.TimeFormat))
		_, _ = io.WriteString(w, specFor("2.0.0", group)+"\n") //nolint:gosec // A fake server of the test.
	}))
	t.Cleanup(s.Close)
	return s
}

func fetch(base string) ([]File, error) { return Fetch(context.Background(), nil, base) }

func TestFetch(t *testing.T) {
	s := newSite(t)
	files, err := fetch(s.URL + "/d")
	if err != nil || !slices.Equal(s.asked, Groups) || len(files) != 12 {
		t.Fatalf("%v %v", s.asked, err)
	}
	first := files[0]
	if first.Group != "booking-engine" || string(first.Body) != specFor("2.0.0", "booking-engine")+"\n" ||
		first.Spec.Version != "2.0.0" || files[11].LastModified.Day() != 12 {
		t.Errorf("%+v", first)
	}
}

func TestFetchRefuses(t *testing.T) {
	other := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(other.Close)
	for name, tt := range map[string]struct {
		part   string
		answer func(w http.ResponseWriter)
	}{
		"a maintenance page": {"JSON", func(w http.ResponseWriter) { _, _ = io.WriteString(w, "<html>down</html>") }},
		"another version":    {"version", func(w http.ResponseWriter) { _, _ = io.WriteString(w, specFor("2.0.1", "social")) }},
		"not found":          {"404", func(w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) }},
		"another host": {"redirect", func(w http.ResponseWriter) {
			w.Header().Set("Location", other.URL+"/social.json")
			w.WriteHeader(http.StatusFound)
		}},
		"cut short": {"EOF", func(w http.ResponseWriter) {
			w.Header().Set("Content-Length", "10000")
			_, _ = io.WriteString(w, specFor("2.0.0", "social"))
		}},
		"too large": {"large", func(w http.ResponseWriter) {
			chunk := strings.Repeat(" ", 1<<20)
			for range maxSize>>20 + 1 {
				if _, err := io.WriteString(w, chunk); err != nil {
					return
				}
			}
		}},
	} {
		s := newSite(t)
		s.answer = func(group string, w http.ResponseWriter) bool {
			if group == "social" {
				tt.answer(w)
			}
			return group == "social"
		}
		files, err := fetch(s.URL + "/d")
		if err == nil || files != nil || !strings.Contains(err.Error(), "social") || !strings.Contains(err.Error(), tt.part) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, base := range []string{"http://example.test/d", "ftp://127.0.0.1/d", "://", ""} {
		if _, err := fetch(base); err == nil || !strings.Contains(err.Error(), "https") {
			t.Errorf("%q: %v", base, err)
		}
	}
}
