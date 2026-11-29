package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	helperDir = "WINK_TEST_REFRESH_DIR"
	helperURL = "WINK_TEST_REFRESH_URL"
	processes = 8
)

// TestHelperProcess is one of many wink processes. It does nothing unless the test below started it.
func TestHelperProcess(t *testing.T) {
	dir, url := os.Getenv(helperDir), os.Getenv(helperURL)
	if dir == "" {
		t.Skip("run by TestManyProcessesShareOneLogin")
	}
	hosts := config.Hosts{API: url, Integrations: url, IAM: url}
	source := NewSource(SourceOptions{Store: plainStore(dir), ProfileID: profile, API: api.Options{Hosts: hosts}})
	client := api.New(api.Options{Hosts: hosts, Tokens: source})
	// All of them start together.
	if _, err := client.Do(context.Background(), api.Request{Path: "/ready", Header: http.Header{"Authorization": {"none"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(context.Background(), api.Request{Path: "/api/thing"}); err != nil {
		t.Fatal(err)
	}
}

// gate answers /ready only once everyone has arrived, and passes the rest on.
func gate(next http.Handler) http.Handler {
	var mu sync.Mutex
	arrived, open := 0, make(chan struct{})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ready" {
			next.ServeHTTP(w, r)
			return
		}
		mu.Lock()
		if arrived++; arrived == processes {
			close(open)
		}
		mu.Unlock()
		select {
		case <-open:
		case <-time.After(30 * time.Second):
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
}

func TestManyProcessesShareOneLogin(t *testing.T) {
	cases := map[string]struct {
		left   time.Duration
		access string
	}{
		"about to expire": {30 * time.Second, access(1)},
		"rejected":        {time.Hour, "fake-access-revoked"},
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			platform := &rotating{generation: 1, expiresIn: 3600, during: func() { time.Sleep(100 * time.Millisecond) }}
			platform.Server = httptest.NewServer(gate(platform))
			defer platform.Close()
			login := platform.login(0)
			login.Expiry = time.Now().Add(tt.left)
			login.AccessToken = credential.Secret(tt.access)
			dir := t.TempDir()
			if err := plainStore(dir).Save(context.Background(), profile, login); err != nil {
				t.Fatal(err)
			}
			var wait sync.WaitGroup
			for range processes {
				wait.Go(func() {
					child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperProcess$") //nolint:gosec // this test binary
					child.Env = append(os.Environ(), helperDir+"="+dir, helperURL+"="+platform.URL)
					if output, err := child.CombinedOutput(); err != nil {
						t.Errorf("%v: %s", err, output)
					}
				})
			}
			wait.Wait()
			if platform.exchanges != 1 || platform.reused != 0 {
				t.Errorf("%d exchanges, %d reused", platform.exchanges, platform.reused)
			}
		})
	}
}
