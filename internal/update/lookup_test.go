package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMain lets Start run this test binary in place of wink.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == Argument {
		helper()
		return
	}
	os.Exit(m.Run())
}

// helper is a slow lookup, which then writes down what it was given.
func helper() {
	time.Sleep(time.Second)
	dir, _ := os.Getwd()
	// Windows cannot remove the directory of the test while a process is in it.
	_ = os.Chdir(os.TempDir())
	report := filepath.Join(os.Getenv("WINK_CONFIG_DIR"), "report")
	_ = os.WriteFile(report+".tmp", []byte(dir+"\n"+strings.Join(os.Environ(), "\n")), 0o600) //nolint:gosec // the test's directory
	_ = os.Rename(report+".tmp", report)                                                      //nolint:gosec // the test's directory
}

func TestStartNeitherWaitsNorPassesCredentials(t *testing.T) {
	t.Setenv("WINK_TOKEN", "invented-token")
	t.Setenv("WINK_CLIENT_SECRET", "invented-secret")
	t.Setenv("WINK_CONFIG_DIR", "elsewhere")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := Start(self, dir); err != nil {
		t.Fatal(err)
	}
	// The helper sleeps before it writes, so a report that is there already was waited for.
	if _, err := os.Stat(filepath.Join(dir, "report")); err == nil {
		t.Error("Start waited for the lookup")
	}
	var report []byte
	for deadline := time.Now().Add(30 * time.Second); report == nil; time.Sleep(20 * time.Millisecond) {
		if report, _ = os.ReadFile(filepath.Join(dir, "report")); report == nil && time.Now().After(deadline) {
			t.Fatal("the lookup did not run")
		}
	}
	lines := strings.Split(string(report), "\n")
	if lines[0] != dir {
		t.Errorf("ran in %s", lines[0])
	}
	var ours []string
	for _, line := range lines[1:] {
		if strings.HasPrefix(line, "WINK_") {
			ours = append(ours, line)
		}
	}
	if !slices.Equal(ours, []string{"WINK_CONFIG_DIR=" + dir}) {
		t.Errorf("it was given %q", ours)
	}
}

func TestStartReportsWhatCannotRun(t *testing.T) {
	if Start(filepath.Join(t.TempDir(), "none"), t.TempDir()) == nil {
		t.Error("no error")
	}
}

func TestWithoutWinkIgnoresCase(t *testing.T) {
	if got := withoutWink([]string{"PATH=/bin", "wink_token=x", "WINK_ENV=prod", "TWINK_X=1"}); !slices.Equal(got, []string{"PATH=/bin", "TWINK_X=1"}) {
		t.Errorf("%q", got)
	}
}

// releases is a fake release endpoint.
func releases(t *testing.T, handler http.HandlerFunc) string {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func TestLookUpKeepsTheVersionAndSendsNothingAboutTheUser(t *testing.T) {
	var got *http.Request
	url := releases(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write([]byte(`{"tag_name":"v1.3.0","name":"v1.3.0","assets":[]}`))
	})
	dir := t.TempDir()
	if err := LookUp(context.Background(), url, dir); err != nil {
		t.Fatal(err)
	}
	if found := (Notifier{Dir: dir}).latest(); found != "1.3.0" {
		t.Errorf("kept %q", found)
	}
	want := http.Header{"Accept": {"application/vnd.github+json"}, "Accept-Encoding": {"gzip"}, "User-Agent": {"wink-cli"}}
	if len(got.Header) != len(want) || got.URL.RawQuery != "" || got.ContentLength != 0 {
		t.Errorf("sent %v %s", got.Header, got.URL)
	}
	for name, value := range want {
		if !slices.Equal(got.Header[name], value) {
			t.Errorf("%s: %q", name, got.Header[name])
		}
	}
}

func TestAFailedLookUpKeepsTheLastAnswer(t *testing.T) {
	answers := map[string]http.HandlerFunc{
		"rate limit": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"tag_name":"v9.0.0"}`))
		},
		"not JSON":     func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`<html>`)) },
		"no tag":       func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) },
		"pre-release":  func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"tag_name":"v9.0.0-rc.1"}`)) },
		"control code": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"tag_name":"v9.0.0\u001b[2J"}`)) },
		"endless answer": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat(" ", answerLimit+1) + `{}`))
		},
	}
	for name, answer := range answers {
		dir := t.TempDir()
		if err := keep(dir, "1.3.0"); err != nil {
			t.Fatal(err)
		}
		if LookUp(context.Background(), releases(t, answer), dir) == nil {
			t.Errorf("%s: no error", name)
		}
		if found := (Notifier{Dir: dir}).latest(); found != "1.3.0" {
			t.Errorf("%s: kept %q", name, found)
		}
	}
	for _, url := range []string{"http://127.0.0.1:1", "://"} {
		if LookUp(context.Background(), url, t.TempDir()) == nil {
			t.Errorf("%s: no error", url)
		}
	}
}

func TestAFailedLookUpShortensTheWaitForTheNext(t *testing.T) {
	dir := t.TempDir()
	if LookUp(context.Background(), "http://127.0.0.1:1", dir) == nil {
		t.Fatal("no error")
	}
	n := Notifier{Dir: dir}
	s, ok := n.load()
	if !ok {
		t.Fatal("no state")
	}
	n.Now = time.Now().Add(retryInterval + time.Minute)
	if !n.elapsed(s.LookedUpAt) {
		t.Errorf("not due an hour later: %v", s.LookedUpAt)
	}
	n.Now = time.Now().Add(retryInterval - time.Minute)
	if n.elapsed(s.LookedUpAt) {
		t.Errorf("due too early: %v", s.LookedUpAt)
	}
}

func TestLookUpGivesUp(t *testing.T) {
	release := make(chan struct{})
	url := releases(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) })
	started := time.Now()
	if LookUp(context.Background(), url, t.TempDir()) == nil {
		t.Error("no error")
	}
	if took := time.Since(started); took > lookupLimit+5*time.Second {
		t.Errorf("took %s", took)
	}
}
