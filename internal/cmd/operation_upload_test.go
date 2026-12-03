package cmd

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

// sample writes a file to upload and returns its path.
func sample(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type sentPart struct{ name, file, kind, content string }

// sentParts are the parts of the one multipart request that the fake server saw.
func sentParts(t *testing.T, e *echo) []sentPart {
	t.Helper()
	if len(e.seen) != 1 {
		t.Fatalf("%d requests", len(e.seen))
	}
	media, params, err := mime.ParseMediaType(e.seen[0].Header.Get("Content-Type"))
	if err != nil || media != "multipart/form-data" {
		t.Fatalf("content type %q: %v", e.seen[0].Header.Get("Content-Type"), err)
	}
	reader := multipart.NewReader(bytes.NewReader([]byte(e.body[0])), params["boundary"])
	var parts []sentPart
	for {
		p, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return parts
		}
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(p)
		parts = append(parts, sentPart{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(content)})
	}
}

func uploadEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

func TestUploadSendsTheFile(t *testing.T) {
	e, env := uploadEnv(t)
	path := sample(t, "fake-photo.png", "\x89PNG\r\n\x1a\n fake")
	if got := runTable(env, "widgets", "widget", "upload", "w1", "--file", path); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	parts := sentParts(t, e)
	if len(parts) != 1 || parts[0] != (sentPart{"file", "fake-photo.png", "image/png", "\x89PNG\r\n\x1a\n fake"}) {
		t.Errorf("%+v", parts)
	}
	if r := e.seen[0]; r.Method != "PUT" || r.URL.Path != "/api/managing-entity/"+hotelID+"/widget/w1/image" {
		t.Errorf("%s %s", r.Method, r.URL.Path)
	}
}

func TestUploadOfSeveralFilesKeepsTheirOrder(t *testing.T) {
	e, env := uploadEnv(t)
	a, b, c := sample(t, "a.txt", "one"), sample(t, "b.txt", "two"), sample(t, "c.txt", "three")
	if got := runTable(env, "widgets", "widget", "ship", "--kind", "k", "--file", b, "--file", a, "--file", c); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	parts := sentParts(t, e)
	if len(parts) != 3 || parts[0].file != "b.txt" || parts[1].file != "a.txt" || parts[2].file != "c.txt" || parts[0].name != "files" {
		t.Errorf("%+v", parts)
	}
	if e.seen[0].URL.RawQuery != "kind=k" {
		t.Errorf("query %q", e.seen[0].URL.RawQuery)
	}
}

func TestUploadRefusals(t *testing.T) {
	e, env := uploadEnv(t)
	one := sample(t, "one.txt", "x")
	two := sample(t, "two.txt", "y")
	missing := filepath.Join(filepath.Dir(one), "gone.txt")
	refusedUnsent(t, e, env, "--file", "widgets", "widget", "upload", "w1")
	// A single file operation takes one.
	refusedUnsent(t, e, env, "one file", "widgets", "widget", "upload", "w1", "--file", one, "--file", two)
	// A bad file anywhere sends nothing, and looks no account up.
	refusedUnsent(t, e, env, "gone.txt", "widgets", "widget", "ship", "--kind", "k", "--file", one, "--file", missing)
	refusedUnsent(t, e, env, "is not a regular file", "widgets", "widget", "upload", "w1", "--file", filepath.Dir(one))
	refusedUnsent(t, e, env, "is empty", "widgets", "widget", "upload", "w1", "--file", sample(t, "empty.txt", ""))
	if e.total != 0 {
		t.Errorf("%d requests: a refusal looked something up", e.total)
	}
}

func TestUploadDryRunShowsPartsNotContent(t *testing.T) {
	e, env := uploadEnv(t)
	path := sample(t, "fake-secret-name.txt", "TOP-SECRET-CONTENT")
	got := runTable(env, "widgets", "widget", "upload", "w1", "--file", path, "--dry-run")
	if got.code != 0 || e.total != 0 {
		t.Fatalf("%+v, %d requests", got, e.total)
	}
	for _, shown := range []string{got.stdout, got.stderr} {
		if strings.Contains(shown, "TOP-SECRET-CONTENT") || strings.Contains(shown, filepath.Dir(path)) {
			t.Errorf("the dry run shows too much: %s", shown)
		}
	}
	object := decode[struct {
		Body struct {
			Multipart []struct {
				Name     string `json:"name"`
				FileName string `json:"filename"`
				Type     string `json:"type"`
				Size     int    `json:"size"`
			} `json:"multipart"`
		}
		Headers map[string][]string
	}](t, got)
	parts := object.Body.Multipart
	if len(parts) != 1 || parts[0].Name != "file" || parts[0].FileName != "fake-secret-name.txt" || parts[0].Size != 18 ||
		!strings.HasPrefix(parts[0].Type, "text/plain") {
		t.Errorf("%+v", parts)
	}
	if types := object.Headers["Content-Type"]; len(types) != 1 || !strings.HasPrefix(types[0], "multipart/form-data; boundary=") {
		t.Errorf("%v", types)
	}
}

func TestUploadHelp(t *testing.T) {
	got := runTable(configDir(t, ""), "widgets", "widget", "upload", "--help")
	if got.code != 0 || !strings.Contains(got.stdout, "--file") || strings.Contains(got.stdout, "Not usable") ||
		!strings.Contains(got.stdout, "wink widgets widget upload <widget> --file <file>") {
		t.Errorf("%+v", got)
	}
	// A large upload may need more time than the usual limit: the help says how.
	if !strings.Contains(got.stdout, "may need a longer --timeout") {
		t.Errorf("the help does not mention --timeout: %s", got.stdout)
	}
	if list := runTable(configDir(t, ""), "widgets", "widget", "ship", "--help"); !strings.Contains(list.stdout, "repeatable") {
		t.Errorf("a list says it is repeatable: %+v", list)
	}
}

// uploadArgs is the option that an upload needs, for tests that run every operation of the table.
func uploadArgs(t *testing.T, o operation.Operation) []string {
	t.Helper()
	if !o.Upload {
		return nil
	}
	return []string{"--file", sample(t, "fake.png", "\x89PNG\r\n\x1a\n fake")}
}
