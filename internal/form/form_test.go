package form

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

	"github.com/wink-travel/cli/internal/clierr"
)

// pngBytes starts like a PNG, so that it is sniffed as one.
var pngBytes = []byte("\x89PNG\r\n\x1a\n fake image")

func put(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type got struct {
	name, file, kind, content string
}

func parse(t *testing.T, b Built) []got {
	t.Helper()
	media, params, err := mime.ParseMediaType(b.ContentType)
	if err != nil || media != "multipart/form-data" {
		t.Fatalf("content type %q: %v", b.ContentType, err)
	}
	reader := multipart.NewReader(bytes.NewReader(b.Body), params["boundary"])
	var parts []got
	for {
		p, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return parts
		}
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(p)
		parts = append(parts, got{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(content)})
	}
}

func usage(t *testing.T, err error, mention, never string) {
	t.Helper()
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Code != clierr.Usage {
		t.Fatalf("want a usage error, got %v", err)
	}
	if mention != "" && !strings.Contains(err.Error(), mention) {
		t.Errorf("message %q should mention %q", err, mention)
	}
	if never != "" && strings.Contains(err.Error(), never) {
		t.Errorf("message %q must not hold %q", err, never)
	}
}

func TestPartsInOrderWithBaseNameAndType(t *testing.T) {
	dir := t.TempDir()
	a := put(t, dir, "deep/er/a.png", pngBytes)
	b := put(t, dir, "noext", pngBytes)
	c := put(t, dir, "data.bin", []byte("\x00\x01\x02 not text"))
	built, err := Build([]Part{{Name: "note", Value: "hello"}, {Name: "files", Path: a, File: true},
		{Name: "files", Path: b, File: true}, {Name: "files", Path: c, File: true}}, MaxBody)
	if err != nil {
		t.Fatal(err)
	}
	parts := parse(t, built)
	want := []got{
		{"note", "", "", "hello"},
		{"files", "a.png", "image/png", string(pngBytes)},
		{"files", "noext", "image/png", string(pngBytes)},
		{"files", "data.bin", "application/octet-stream", "\x00\x01\x02 not text"},
	}
	if len(parts) != len(want) {
		t.Fatalf("got %d parts", len(parts))
	}
	for i := range want {
		if parts[i] != want[i] {
			t.Errorf("part %d: got %+v, want %+v", i, parts[i], want[i])
		}
	}
	if len(built.Summary) != 4 || built.Summary[1].FileName != "a.png" || built.Summary[1].Size != int64(len(pngBytes)) ||
		built.Summary[0].FileName != "" || built.Summary[0].Name != "note" {
		t.Errorf("summary: %+v", built.Summary)
	}
}

func TestSummaryHoldsNoContentOrDirectory(t *testing.T) {
	dir := t.TempDir()
	p := put(t, dir, "s.txt", []byte("TOPSECRET"))
	built, err := Build([]Part{{Name: "files", Path: p, File: true}}, MaxBody)
	if err != nil {
		t.Fatal(err)
	}
	if shown := toString(built.Summary); strings.Contains(shown, "TOPSECRET") || strings.Contains(shown, dir) {
		t.Errorf("summary shows too much: %s", shown)
	}
}

func toString(s []Summary) string {
	var out strings.Builder
	for _, x := range s {
		out.WriteString(x.Name + "|" + x.FileName + "|" + x.Type + "\n")
	}
	return out.String()
}

func TestSameFileTwiceAndOddNames(t *testing.T) {
	dir := t.TempDir()
	odd := put(t, dir, "a \"q\" é.txt", []byte("x"))
	built, err := Build([]Part{{Name: "files", Path: odd, File: true}, {Name: "files", Path: odd, File: true}}, MaxBody)
	if err != nil {
		t.Fatal(err)
	}
	parts := parse(t, built)
	if len(parts) != 2 || parts[0].file != "a \"q\" é.txt" || parts[1].file != parts[0].file {
		t.Errorf("parts: %+v", parts)
	}
}

func TestRefusals(t *testing.T) {
	dir := t.TempDir()
	good := put(t, dir, "good.txt", []byte("ok"))
	empty := put(t, dir, "empty.txt", nil)
	big := put(t, dir, "big.txt", []byte("0123456789ab"))
	cases := []struct {
		name  string
		parts []Part
		max   int64
		say   string
	}{
		{"missing", []Part{{Name: "f", Path: good, File: true}, {Name: "f", Path: filepath.Join(dir, "nope.txt"), File: true}}, MaxBody, "nope.txt"},
		{"directory", []Part{{Name: "f", Path: dir, File: true}}, MaxBody, "not a regular file"},
		{"empty", []Part{{Name: "f", Path: empty, File: true}}, MaxBody, "empty"},
		{"over the cap", []Part{{Name: "f", Path: big, File: true}}, 10, "too large"},
		{"two files over the cap", []Part{{Name: "f", Path: good, File: true}, {Name: "f", Path: big, File: true}}, 12, "too large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			built, err := Build(c.parts, c.max)
			usage(t, err, c.say, "0123456789")
			if built.Body != nil {
				t.Error("a body was built")
			}
		})
	}
}

func TestFileThatGrewAfterTheCheckIsRefused(t *testing.T) {
	dir := t.TempDir()
	p := put(t, dir, "g.txt", []byte("0123456789"))
	checked = func() { _ = os.WriteFile(p, []byte("0123456789-and-much-more"), 0o600) }
	t.Cleanup(func() { checked = func() {} })
	_, err := Build([]Part{{Name: "f", Path: p, File: true}}, 12)
	usage(t, err, "too large", "")
}

func TestPartNameWithControlCharacterIsRefused(t *testing.T) {
	p := put(t, t.TempDir(), "a.txt", []byte("x"))
	for _, name := range []string{"a\r\nX-Evil: 1", "a\x00b", "tab\tname"} {
		for _, part := range []Part{{Name: name, Value: "v"}, {Name: name, Path: p, File: true}} {
			built, err := Build([]Part{part}, MaxBody)
			usage(t, err, "control character", "X-Evil")
			if built.Body != nil {
				t.Errorf("%q: a body was built", name)
			}
		}
	}
}

// The type of a common media file does not depend on the tables of the machine.
func TestKnownTypesDoNotDependOnTheMachine(t *testing.T) {
	for name, want := range map[string]string{
		"a.MOV": "video/quicktime", "a.mp4": "video/mp4", "a.mkv": "video/x-matroska", "a.avi": "video/x-msvideo",
		"a.tif": "image/tiff", "a.tiff": "image/tiff", "a.heic": "image/heic", "a.bmp": "image/bmp",
		"a.mp3": "audio/mpeg", "a.wav": "audio/wav",
	} {
		if got := typeOf(name, []byte("not sniffed")); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	if len(knownTypes) < 10 {
		t.Errorf("%d known types", len(knownTypes))
	}
}
