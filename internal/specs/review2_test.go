package specs

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSummaryIgnoresBuildMetadata(t *testing.T) {
	if got := Summary("1.0.2", "1.0.3+a", nil); strings.Contains(got, "older") {
		t.Errorf("%s", got)
	}
	if got := Summary("1.0.3+b", "1.0.2+z", nil); !strings.Contains(got, "older") {
		t.Errorf("%s", got)
	}
}

// A record that says the wrong thing about unchanged files has to be repaired.
func TestWriteRepairsTheRecord(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specs")
	record := filepath.Join(dir, "SOURCE.json")
	for _, damage := range [][2]string{{"example.test/d", "mirror.test/d"}, {`"version": "1.0.0"`, `"version": "0.0.1"`}} {
		written(t, dir, "1.0.0", monday)
		content, err := os.ReadFile(record) //nolint:gosec // The test made it.
		if err != nil {
			t.Fatal(err)
		}
		damaged := strings.Replace(string(content), damage[0], damage[1], 1)
		if damaged == string(content) {
			t.Fatalf("%v: nothing to damage", damage)
		}
		if err := os.WriteFile(record, []byte(damaged), 0o600); err != nil { //nolint:gosec // The test made the path.
			t.Fatal(err)
		}
		if !written(t, dir, "1.0.0", monday) {
			t.Errorf("%v was kept", damage)
		}
	}
}

func TestReadRefusesAPathItemReference(t *testing.T) {
	for _, paths := range []string{
		`"/a":{"$ref":"#/components/schemas/A"}`,
		`"/a":{"get":{"operationId":"x"}},"/b":{"$ref":"#/components/schemas/A"}`,
	} {
		if _, err := Read([]byte(document("1", paths))); err == nil || !strings.Contains(err.Error(), "$ref") {
			t.Errorf("%s: %v", paths, err)
		}
	}
}

func TestReadAllowsExtensionsUnderPaths(t *testing.T) {
	got, err := Read([]byte(document("1", `"x-owner":"team","x-list":[1],"/a":{"get":{"operationId":"x"}}`)))
	if err != nil || len(got.Operations) != 1 {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := Read([]byte(document("1", `"/a":"text"`))); err == nil || !strings.Contains(err.Error(), "/a") {
		t.Errorf("%v", err)
	}
}

// Sample data may look like anything; a "$ref" there refers to nothing.
func TestReadLeavesSampleDataAlone(t *testing.T) {
	sample := `{"$ref":"abc"}`
	for _, member := range []string{
		`"example":` + sample, `"default":` + sample, `"const":` + sample, `"enum":[` + sample + `]`,
		`"examples":[` + sample + `]`, `"examples":{"one":{"value":` + sample + `}}`,
	} {
		if _, err := Read([]byte(document("1", `"/a":{"get":{"operationId":"x",`+member+`}}`))); err != nil {
			t.Errorf("%s: %v", member, err)
		}
	}
	// Where these words are names rather than keywords, references still count.
	missing := `{"$ref":"#/components/schemas/Missing"}`
	for _, member := range []string{
		`"properties":{"default":` + missing + `}`, `"properties":{"example":` + missing + `}`,
		`"responses":{"default":` + missing + `}`, `"examples":{"one":` + missing + `}`,
		`"schemas":{"value":` + missing + `}`,
	} {
		if _, err := Read([]byte(document("1", `"/a":{"get":{"operationId":"x",`+member+`}}`))); err == nil {
			t.Errorf("%s: accepted", member)
		}
	}
}

func TestReadFollowsPercentEncodedRefs(t *testing.T) {
	paths := `"/a/{id}":{"get":{"operationId":"x"}},"/b":{"get":{"operationId":"y","a":{"$ref":"#/paths/~1a~1%7Bid%7D/get"}}}`
	if _, err := Read([]byte(document("1", paths))); err != nil {
		t.Error(err)
	}
}

// When the new copy cannot be put in place and the old one cannot be put back, the old one is kept.
func TestWriteKeepsTheOldCopyWhenItCannotRestoreIt(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "specs")
	written(t, dir, "1.0.0", monday)
	original := rename
	t.Cleanup(func() { rename = original })
	rename = func(from, to string) error {
		if to == dir {
			return errors.New("held by another program")
		}
		return original(from, to)
	}
	_, err := Write(dir, "https://example.test/d", fetched(t, "2.0.0", monday))
	if err == nil {
		t.Fatal("no error")
	}
	kept, _ := filepath.Glob(filepath.Join(parent, ".specs-*", "old"))
	if len(kept) != 1 || !strings.Contains(err.Error(), kept[0]) {
		t.Fatalf("%v: %v", kept, err)
	}
	if source, _, err := Load(kept[0]); err != nil || source.Version != "1.0.0" {
		t.Errorf("%+v %v", source, err)
	}
}

// flaky is a site whose social group fails a number of times before it answers.
func flaky(t *testing.T, failures int, fail func(w http.ResponseWriter)) (*site, *int) {
	t.Helper()
	s := newSite(t)
	hits := 0
	s.answer = func(group string, w http.ResponseWriter) bool {
		if group != "social" {
			return false
		}
		if hits++; hits <= failures {
			fail(w)
			return true
		}
		return false
	}
	return s, &hits
}

func TestFetchRetries(t *testing.T) {
	unavailable := func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) }
	cases := map[string]func(w http.ResponseWriter){
		"unavailable": unavailable,
		"busy":        func(w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) },
		"dropped":     func(http.ResponseWriter) { panic(http.ErrAbortHandler) },
		"cut short": func(w http.ResponseWriter) {
			w.Header().Set("Content-Length", "10000")
			_, _ = io.WriteString(w, "{")
		},
	}
	for name, fail := range cases {
		s, hits := flaky(t, 2, fail)
		if files, err := fetch(s.URL + "/d"); err != nil || len(files) != 12 || *hits != 3 {
			t.Errorf("%s: %v after %d", name, err, *hits)
		}
	}
	s, hits := flaky(t, 100, unavailable)
	if _, err := fetch(s.URL + "/d"); err == nil || !strings.Contains(err.Error(), "503") || *hits != attempts {
		t.Errorf("%v after %d", err, *hits)
	}
	// What another try cannot change is not tried again.
	for name, fail := range map[string]func(w http.ResponseWriter){
		"not found":  func(w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) },
		"not a spec": func(w http.ResponseWriter) { _, _ = io.WriteString(w, "<html>") },
		"redirected": func(w http.ResponseWriter) {
			w.Header().Set("Location", "https://elsewhere.test/")
			w.WriteHeader(http.StatusFound)
		},
	} {
		s, hits := flaky(t, 100, fail)
		if _, err := fetch(s.URL + "/d"); err == nil || *hits != 1 {
			t.Errorf("%s: %v after %d", name, err, *hits)
		}
	}
}

func TestFetchStopsWaitingWhenCancelled(t *testing.T) {
	s, hits := flaky(t, 100, func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) })
	original := pause
	t.Cleanup(func() { pause = original })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pause = func(ctx context.Context, _ time.Duration) error {
		cancel()
		return original(ctx, time.Hour)
	}
	if _, err := Fetch(ctx, nil, s.URL+"/d"); !errors.Is(err, context.Canceled) || *hits != 1 {
		t.Errorf("%v after %d", err, *hits)
	}
}
