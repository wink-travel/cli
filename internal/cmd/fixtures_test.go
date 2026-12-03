package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/cmd/generated"
)

// fixture is one replayed operation: the command, the request it must send, and the answer a server
// gives. The files hold invented values shaped by the published specs, never a recording of a live
// account, so none can hold a secret.
type fixture struct {
	Command  []string        `json:"command"`
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Status   int             `json:"status"`
	Response json.RawMessage `json:"response"`
	Want     []string        `json:"want"`
}

func loadFixtures(t *testing.T) map[string]fixture {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", "fixtures", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	found := map[string]fixture{}
	for _, path := range paths {
		content, err := os.ReadFile(path) //nolint:gosec // a fixed testdata glob
		if err != nil {
			t.Fatal(err)
		}
		var f fixture
		if err := json.Unmarshal(content, &f); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		found[strings.TrimSuffix(filepath.Base(path), ".json")] = f
	}
	return found
}

// Each fixture is sent through the real command to a server that answers with the recorded body.
func TestFixturesReplay(t *testing.T) {
	for name, f := range loadFixtures(t) {
		t.Run(name, func(t *testing.T) {
			e := newEcho(t)
			e.answer = func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(f.Status)
				_, _ = w.Write(f.Response)
			}
			env := e.loggedIn(t, "    account: "+hotelID+"\n")
			got := wink(t, env, append(append([]string{}, f.Command...), "-o", "json")...)
			if len(e.seen) != 1 {
				t.Fatalf("%d requests sent, want 1", len(e.seen))
			}
			sentRequest := e.seen[0]
			wantPath := strings.ReplaceAll(f.Path, "{account}", hotelID)
			if sentRequest.Method != f.Method || sentRequest.URL.Path != wantPath {
				t.Errorf("sent %s %s, want %s %s", sentRequest.Method, sentRequest.URL.Path, f.Method, wantPath)
			}
			if sentRequest.Header.Get("Authorization") != "Bearer "+accessToken {
				t.Error("the request carried no bearer token")
			}
			for _, want := range f.Want {
				if !strings.Contains(got.stdout, want) {
					t.Errorf("output lacks %q: %s", want, got.stdout)
				}
			}
		})
	}
}

// A fixture that names an operation the table no longer has, or at another path, is stale; and no
// group may go without one, apart from those whose operations all need an argument.
func TestFixturesMatchTheTableAndCoverEveryGroup(t *testing.T) {
	table := generated.Operations()
	covered := map[string]bool{}
	for name, f := range loadFixtures(t) {
		if len(f.Command) == 0 {
			t.Errorf("%s: no command", name)
			continue
		}
		ok := false
		for _, o := range table {
			if strings.Join(words(o), " ") == strings.Join(f.Command, " ") {
				ok = o.Method == f.Method && strings.ReplaceAll(o.Path, "{managingEntityIdentifier}", "{account}") == f.Path
			}
		}
		if !ok {
			t.Errorf("%s: no operation %v with %s %s", name, f.Command, f.Method, f.Path)
		}
		covered[f.Command[0]] = true
	}
	for _, o := range table {
		if !covered[o.Group] && o.Group != "travel-agent" {
			t.Errorf("group %q has no fixture", o.Group)
		}
		covered[o.Group] = true
	}
}
