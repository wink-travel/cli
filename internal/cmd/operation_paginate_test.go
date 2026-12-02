package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// pagedTable is a made-up table with two operations whose answer is a page, and one that is not.
func pagedTable() []operation.Operation {
	op := func(verb, method, path string) operation.Operation {
		return operation.Operation{Group: "pages", Verb: verb, Method: method, Path: path, Short: "Does " + verb, Long: "Does " + verb + ".",
			Host: operation.API, Account: "managingEntityIdentifier"}
	}
	list := op("list", "GET", ofAccount+"/item/list")
	list.Paged, list.Columns = true, []string{"id", "name"}
	list.Query = []operation.Query{{Name: "page", Label: "page", Kind: operation.Integer}, {Name: "size", Label: "size", Kind: operation.Integer}}
	search := op("search", "POST", ofAccount+"/item/search")
	search.Paged, search.Columns, search.Body = true, []string{"name", "id"}, operation.OptionalBody
	search.Fields = []operation.Field{{Name: "page", Label: "page", Kind: operation.Integer}, {Name: "size", Label: "size", Kind: operation.Integer}}
	// A grid asks by skip and take: its page is shown as a page and cannot be followed.
	grid := op("grid", "POST", ofAccount+"/item/grid")
	grid.Paged, grid.Columns, grid.Body = true, []string{"id"}, operation.OptionalBody
	grid.Fields = []operation.Field{{Name: "skip", Label: "skip", Kind: operation.Integer}, {Name: "take", Label: "take", Kind: operation.Integer}}
	plain := op("plain", "GET", ofAccount+"/item/plain")
	// A page that is asked for by other words than page cannot be followed, but it is still shown as a page.
	numbered := op("numbered", "GET", ofAccount+"/item/numbered")
	numbered.Paged, numbered.Columns = true, []string{"id", "name"}
	numbered.Query = []operation.Query{{Name: "pageNumber", Label: "page-number", Kind: operation.Integer}}
	return []operation.Operation{list, plain, search, numbered, grid}
}

func runPaged(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader("")
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, pagedTable()), args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

// pagesOf serves five items in pages of two, as the platform's Page does.
func pagesOf(e *echo) {
	e.answer = func(w http.ResponseWriter, r *http.Request) {
		page := 0
		if r.Method == http.MethodGet {
			page, _ = strconv.Atoi(r.URL.Query().Get("page"))
		} else {
			// The fake has read the body already and keeps it.
			e.mu.Lock()
			content := e.body[len(e.body)-1]
			e.mu.Unlock()
			var asked struct{ Page int }
			_ = json.Unmarshal([]byte(content), &asked)
			page = asked.Page
		}
		var items []string
		for i := page * 2; i < min(page*2+2, 5); i++ {
			items = append(items, fmt.Sprintf(`{"id":"i%d","name":"n%d","other":{"a":1}}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"content":[%s],"number":%d,"size":2,"totalPages":3,"totalElements":5}`, strings.Join(items, ","), page)
	}
}

func pagedEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	pagesOf(e)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

func TestPaginateOption(t *testing.T) {
	_, env := pagedEnv(t)
	if got := runPaged(env, "pages", "list", "--paginate"); got.code != 0 {
		t.Errorf("%+v", got)
	}
	if got := runPaged(env, "pages", "plain", "--paginate"); got.code != clierr.Usage || got.stdout != "" {
		t.Errorf("a command that is no page has no --paginate: %+v", got)
	}
	if help := runPaged(env, "pages", "list", "--help"); !strings.Contains(help.stdout, "--paginate") {
		t.Errorf("%s", help.stdout)
	}
	// A GET that does not take page cannot be followed: no option, but the rows of its page are shown.
	if got := runPaged(env, "pages", "numbered", "--paginate"); got.code != clierr.Usage {
		t.Errorf("%+v", got)
	}
	if got := runPaged(env, "pages", "grid", "--paginate"); got.code != clierr.Usage {
		t.Errorf("a grid is asked by skip and take: %+v", got)
	}
	if got := runPaged(env, "pages", "numbered", "-o", "table"); got.code != 0 || !strings.HasPrefix(got.stdout, "ID  NAME\n") {
		t.Errorf("%+v", got)
	}
}

func TestPaginateAllPages(t *testing.T) {
	e, env := pagedEnv(t)
	got := runPaged(env, "pages", "list", "--paginate", "--size", "2")
	var merged struct{ Content []struct{ ID string } }
	if got.code != 0 || json.Unmarshal([]byte(got.stdout), &merged) != nil || len(merged.Content) != 5 || merged.Content[4].ID != "i4" {
		t.Fatalf("%+v", got)
	}
	var pages []string
	for _, r := range e.seen {
		pages = append(pages, r.URL.Query().Get("page"))
		if r.URL.Query().Get("size") != "2" {
			t.Errorf("--size is not kept: %s", r.URL.RawQuery)
		}
	}
	if strings.Join(pages, ",") != ",1,2" {
		t.Errorf("pages asked for: %q", pages)
	}
}

func TestPaginateSearch(t *testing.T) {
	e, env := pagedEnv(t)
	got := runPaged(env, "pages", "search", "--paginate", "--data", `{"page":0,"size":2}`)
	if got.code != 0 || len(e.seen) != 3 || !strings.Contains(got.stdout, `"i4"`) {
		t.Errorf("%+v, %d requests", got, len(e.seen))
	}
	for name, args := range map[string][]string{
		"empty body": {"pages", "search", "--paginate", "--data", "{}"},
		"no body":    {"pages", "search", "--paginate"},
		"a list":     {"pages", "search", "--paginate", "--data", "[]"},
	} {
		before := len(e.seen)
		if bad := runPaged(env, args...); bad.code != clierr.Usage || !strings.Contains(bad.stderr, "--paginate") || len(e.seen) != before {
			t.Errorf("%s: %+v, %d sent", name, bad, len(e.seen)-before)
		}
	}
}

func TestPaginateDryRun(t *testing.T) {
	e, env := pagedEnv(t)
	got := runPaged(env, "pages", "list", "--paginate", "--dry-run")
	var shown struct {
		DryRun bool
		Note   string
	}
	if got.code != 0 || len(e.seen) != 0 || json.Unmarshal([]byte(got.stdout), &shown) != nil || !shown.DryRun || !strings.Contains(shown.Note, "--paginate") {
		t.Errorf("%+v, %d requests", got, len(e.seen))
	}
}

func TestTableShowsRowsOfAPage(t *testing.T) {
	_, env := pagedEnv(t)
	got := runPaged(env, "pages", "list", "-o", "table")
	if got.code != 0 || got.stdout != "ID  NAME\ni0  n0\ni1  n1\n" || got.stderr != "page 1 of 3, 5 items\n" {
		t.Errorf("%+v", got)
	}
	if named := runPaged(env, "pages", "list", "--columns", "name"); named.stdout != "NAME\nn0\nn1\n" {
		t.Errorf("--columns replaces the defaults, and chooses the table: %+v", named)
	}
	// The search has its own order of columns.
	if search := runPaged(env, "pages", "search", "-o", "table"); search.stdout != "NAME  ID\nn0    i0\nn1    i1\n" {
		t.Errorf("%+v", search)
	}
	for name, args := range map[string][]string{
		"json": {"-o", "json"}, "yaml": {"-o", "yaml"}, "jq": {"--jq", ".totalPages"}, "none": nil,
	} {
		other := runPaged(env, append([]string{"pages", "list"}, args...)...)
		if other.code != 0 || other.stderr != "" || !strings.Contains(other.stdout, "otalPages") && name != "jq" && name != "none" {
			t.Errorf("%s: %+v", name, other)
		}
		if name == "jq" && strings.TrimSpace(other.stdout) != "3" || name == "none" && !strings.Contains(other.stdout, `"totalElements"`) {
			t.Errorf("%s: %+v", name, other)
		}
	}
	merged := runPaged(env, "pages", "list", "--paginate", "-o", "table")
	if merged.code != 0 || strings.Count(merged.stdout, "\n") != 6 || merged.stderr != "" {
		t.Errorf("every item and no footer: %+v", merged)
	}
}

// The line about the other pages comes only once the table is shown.
func TestNoFooterOfATableThatFails(t *testing.T) {
	_, env := pagedEnv(t)
	got := runPaged(env, "pages", "list", "--columns", "nope")
	if got.code == 0 || strings.Contains(got.stderr, "page 1 of") || got.stdout != "" {
		t.Errorf("%+v", got)
	}
}

func TestTableOfOddPages(t *testing.T) {
	e, env := pagedEnv(t)
	for name, body := range map[string]string{
		"null content":   `{"content":null,"number":0,"size":2,"totalPages":1,"totalElements":0}`,
		"no content":     `{"number":0}`,
		"text content":   `{"content":"x"}`,
		"a list of text": `{"content":["a","b"],"number":0,"size":2,"totalPages":2,"totalElements":3}`,
		"not an object":  `[1,2]`,
		"an empty page":  `{"content":[],"number":0,"size":2,"totalPages":1,"totalElements":0}`,
		"odd numbers":    `{"content":[{"id":"a"}],"number":"x","totalPages":"y"}`,
	} {
		e.answers(200, "application/json", body)
		got := runPaged(env, "pages", "list", "-o", "table")
		if got.code != 0 || (got.stderr != "") != (name == "a list of text") {
			t.Errorf("%s: %+v", name, got)
		}
		if name == "an empty page" && got.stdout != "" {
			t.Errorf("%s: %+v", name, got)
		}
		if name == "a list of text" && !strings.Contains(got.stdout, "a") {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
