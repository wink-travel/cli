package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// pages makes the fake answer five items, two to a page, whichever way a page is asked for.
func (e *echo) pages(t *testing.T, during func(number int, w http.ResponseWriter) bool) {
	t.Helper()
	e.answer = func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		body := e.body[len(e.body)-1]
		e.mu.Unlock()
		number, _ := strconv.Atoi(r.URL.Query().Get("page"))
		for name, scale := range map[string]int{`"page":`: 1, `"skip":`: 2} {
			if _, after, found := strings.Cut(body, name); found {
				n, _ := strconv.Atoi(after[:strings.IndexAny(after+"}", ",}")])
				number = n / scale
			}
		}
		if during != nil && during(number, w) {
			return
		}
		var content []string
		for i := number * 2; i < min(5, number*2+2); i++ {
			content = append(content, fmt.Sprintf(`{"n":%d}`, i))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fmt.Sprintf(`{"content":[%s],"number":%d,"size":2,"totalPages":3,"totalElements":5}`,
			strings.Join(content, ","), number))
	}
}

func TestAPIPaginate(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	e.pages(t, nil)
	for _, args := range [][]string{
		{"/api/{account}/list?size=2"},
		{"/api/search", "-F", "page=0", "-F", "size=2"},
		{"/api/grid", "--input", fileOf(t, `{"skip":0,"take":2}`)},
	} {
		before := len(e.seen)
		got := wink(t, env, append([]string{"api", "--paginate", "--jq", ".content[].n"}, args...)...)
		if got.stdout != "0\n1\n2\n3\n4\n" || len(e.seen) != before+3 {
			t.Errorf("%v: %q in %d requests", args, got.stdout, len(e.seen)-before)
		}
	}
}

func TestAPIPaginateRefuses(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, args := range [][]string{
		{"-i"}, {"-X", "PUT"}, {"-X", "HEAD"}, {"-f", "name=x"}, {"--input", fileOf(t, `{"take":2,"group":[{}]}`)},
	} {
		// The account would have to be looked up, which must not happen first.
		failsWith(t, callAPI(env, append([]string{"/api/{account}", "--account", "Fake Hotel One", "--paginate"}, args...)...), 2,
			"--paginate")
	}
	if len(e.seen) != 0 {
		t.Errorf("sent %d", len(e.seen))
	}
}

func TestAPIPaginateFails(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	e.pages(t, func(number int, w http.ResponseWriter) bool {
		if number == 1 {
			w.WriteHeader(http.StatusForbidden)
		}
		return number == 1
	})
	failsWith(t, callAPI(env, "/api/list", "--paginate"), 4, "page 2")
	e.answers(200, "application/json", `[1,2]`)
	failsWith(t, callAPI(env, "/api/list", "--paginate"), 1, "not a page")
}

func TestAPIPaginateInterrupted(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.pages(t, func(number int, _ http.ResponseWriter) bool {
		if number == 1 {
			cancel()
		}
		return false
	})
	got := answering(ctx, env, strings.NewReader(""), "api", "/api/list", "--paginate")
	if got.code != 1 || got.stdout != "" || len(e.seen) > 2 {
		t.Errorf("%+v after %d requests", got, len(e.seen))
	}
}
