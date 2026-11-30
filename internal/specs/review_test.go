package specs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hooked is a spec with one path and these webhooks.
func hooked(webhooks string) string {
	return strings.Replace(document("1", `"/a":{"get":{"operationId":"x"}}`), `"paths":`, `"webhooks":{`+webhooks+`},"paths":`, 1)
}

// The platform describes the events it sends under "webhooks", and they change like operations.
func TestReadWebhooks(t *testing.T) {
	got, err := Read([]byte(hooked(`"b.made":{"post":{"operationId":"b.made"}},"a.gone":{"post":{"operationId":"a.gone"}}`)))
	want := []Operation{{"POST", "a.gone", "a.gone"}, {"POST", "b.made", "b.made"}}
	if err != nil || !slices.Equal(got.Events, want) || len(got.Operations) != 1 {
		t.Errorf("%+v %v", got, err)
	}
	for part, webhooks := range map[string]string{
		"operationId": `"e":{"post":{}}`,
		"twice":       `"e":{"post":{"operationId":"x"}}`,
	} {
		if _, err := Read([]byte(hooked(webhooks))); err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("%s: %v", part, err)
		}
	}
}

func TestCompareWebhooks(t *testing.T) {
	was := Spec{Version: "1", Events: []Operation{{"POST", "a.made", "a.made"}}}
	now := Spec{Version: "2"}
	got := Compare(map[string]Spec{"webhooks": was}, map[string]Spec{"webhooks": now})
	if len(got) != 1 || !slices.Equal(got[0].Removed, []Operation{{"POST", "webhook a.made", "a.made"}}) {
		t.Errorf("%+v", got)
	}
}

// The summary goes into a public pull request, where "@name" notifies a person and "<!--" hides
// what follows.
func TestReadRefusesTextThatCouldEscape(t *testing.T) {
	one := `"/a":{"get":{"operationId":"x"}}`
	for name, body := range map[string]string{
		"version":      document("4.0 @someone <!--", one),
		"a backtick":   document("1", `"/a\u0060 @someone":{"get":{"operationId":"x"}}`),
		"a newline":    document("1", `"/a":{"get":{"operationId":"x\n@someone"}}`),
		"an event":     hooked(`"e\u0060":{"post":{"operationId":"e"}}`),
		"a control id": document("1", `"/a":{"get":{"operationId":"x\u0007"}}`),
	} {
		if _, err := Read([]byte(body)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, version := range []string{"39.3.0", "40.0.0-SNAPSHOT", "1.0.0+build.5"} {
		if _, err := Read([]byte(document(version, one))); err != nil {
			t.Error(err)
		}
	}
}

// Opening a folder in Finder or Explorer leaves such a file behind.
func TestWriteDropsSystemFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specs")
	written(t, dir, "1.0.0", monday)
	for _, name := range []string{".DS_Store", "Thumbs.db", "desktop.ini"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if written(t, dir, "1.0.0", monday) {
		t.Error("they are no change")
	}
	if !written(t, dir, "2.0.0", monday) || len(names(t, dir)) != 13 {
		t.Errorf("%v", names(t, dir))
	}
}
