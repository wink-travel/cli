package cmd

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/operation"
)

// grids serves five items in pages of two as a grid does: the page is nested next to member, its total
// is only a lower bound, and "last" stays false while a full page is served. fail is the page that fails.
func grids(e *echo, member string, fail int) {
	served := 0
	e.answer = func(w http.ResponseWriter, _ *http.Request) {
		number := served % 3
		served++
		if number == fail {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"title":"Bad Request"}`)
			return
		}
		var items []string
		for i := number * 2; i < min(number*2+2, 5); i++ {
			items = append(items, fmt.Sprintf(`{"id":"i%d"}`, i))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{%q:{"of":%d},"page":{"content":[%s],"number":%d,"size":2,"totalPages":1,"totalElements":2,"last":%t}}`,
			member, served, strings.Join(items, ","), number, len(items) < 2)
	}
}

// The real commands of both shapes follow every page, and a table shows the rows of page.content.
func TestPaginateGridCommands(t *testing.T) {
	for member, c := range map[string]struct {
		id     string
		extras []string
	}{
		"list":  {"search-grid-latest", []string{"page:0", "size:2"}},
		"funds": {"search-bookings", []string{"skip:0", "take:2"}},
	} {
		o := tableOperation(t, c.id)
		command, body := words(o), requiredBody(o, c.extras...)
		data := []string{"--data", body}
		e := newEcho(t)
		env := e.loggedIn(t, "    account: "+hotelID+"\n")
		grids(e, member, -1)
		args := append(append(command, "--paginate"), data...)
		got := wink(t, env, append(args, "--jq", `[.`+member+`.of, .page.content[].id] | join(" ")`)...)
		if got.code != 0 || got.stdout != "1 i0 i1 i2 i3 i4\n" || len(e.seen) != 3 {
			t.Errorf("%s: %+v, %d requests", member, got, len(e.seen))
		}
		grids(e, member, -1)
		if table := wink(t, env, append(args, "-o", "table")...); table.code != 0 || !strings.Contains(table.stdout, "i4") || strings.Contains(table.stderr, "items") {
			t.Errorf("%s: table %+v", member, table)
		}
		grids(e, member, -1)
		if one := wink(t, env, append(words(o), "--data", body, "-o", "table")...); !strings.Contains(one.stderr, "page 1, 2 rows: there may be more") {
			t.Errorf("%s: one full page %+v", member, one)
		}
		grids(e, member, 1)
		if failed := invokeWith(false, env, args...); failed.code == 0 || failed.stdout != "" || !strings.Contains(failed.stderr, "page 2") {
			t.Errorf("%s: a failure midway %+v", member, failed)
		}
		grids(e, member, -1)
		if raw := wink(t, env, append([]string{"api", "/api/x/grid", "--paginate", "--jq", ".page.content | length"}, "--input", fileOf(t, body))...); raw.stdout != "5\n" {
			t.Errorf("%s: wink api %+v", member, raw)
		}
		if usage := invokeWith(false, env, append(words(o), "--paginate")...); usage.code != clierr.Usage {
			t.Errorf("%s: without a page in the body %+v", member, usage)
		}
	}
}

func tableOperation(t *testing.T, id string) operation.Operation {
	t.Helper()
	for _, o := range generated.Operations() {
		if o.ID == id {
			return o
		}
	}
	t.Fatalf("no operation %s", id)
	return operation.Operation{}
}
