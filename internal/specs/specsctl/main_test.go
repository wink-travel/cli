package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func serve(t *testing.T, version *string, broken *bool) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		group := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), ".json")
		if *broken && group == "social" {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		//nolint:gosec // A fake server of the test.
		_, _ = io.WriteString(w, `{"openapi":"3.1.0","info":{"version":"`+*version+`"},"paths":{"/`+group+
			`":{"get":{"operationId":"x-`+*version+`"}}}}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func ctl(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(context.Background(), args, func(string) string { return "" }, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunFetch(t *testing.T) {
	version, broken := "1.0.0", false
	base := serve(t, &version, &broken)
	dir := filepath.Join(t.TempDir(), "specs")
	summary := filepath.Join(t.TempDir(), "summary.md")
	args := []string{"fetch", "-dir", dir, "-base", base, "-summary", summary}
	if code, out, errOut := ctl(args...); code != 0 || !strings.Contains(out, "1.0.0") {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	if code, out, _ := ctl(args...); code != 0 || !strings.Contains(out, "nothing changed") {
		t.Errorf("%d %s", code, out)
	}
	version = "2.0.0"
	code, out, _ := ctl(args...)
	text, err := os.ReadFile(summary) //nolint:gosec // The test made it.
	if code != 0 || err != nil || !strings.Contains(string(text), "x-2.0.0") || !strings.Contains(out, "1.0.0 → 2.0.0") {
		t.Errorf("%d %s %v", code, text, err)
	}
	broken = true
	if code, _, errOut := ctl(args...); code != 1 || !strings.Contains(errOut, "social") {
		t.Errorf("%d %s", code, errOut)
	}
}

func TestRunRefuses(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}, {"fetch", "-nope"}, {"fetch", "extra"}} {
		if code, _, errOut := ctl(args...); code != 2 || errOut == "" {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
}
