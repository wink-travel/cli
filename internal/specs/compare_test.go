package specs

import (
	"slices"
	"strings"
	"testing"
)

func spec(version string, operations ...Operation) Spec {
	return Spec{Version: version, Operations: operations}
}

func TestCompare(t *testing.T) {
	kept, gone := Operation{"GET", "/kept", "kept"}, Operation{"GET", "/gone", "gone"}
	added := Operation{"POST", "/new", "fresh"}
	earlier, later := Operation{"GET", "/r", "old_name"}, Operation{"GET", "/r", "newName"}
	from, to := Operation{"GET", "/here", "mover"}, Operation{"PUT", "/there", "mover"}
	was := map[string]Spec{
		"a": spec("1", kept, gone, earlier, from), "same": spec("1", kept), "dropped": spec("1", gone),
	}
	now := map[string]Spec{
		"a": spec("2", kept, added, later, to), "same": spec("2", kept), "born": spec("2", added),
	}
	got := Compare(was, now)
	var groups []string
	for _, c := range got {
		groups = append(groups, c.Group)
	}
	if !slices.Equal(groups, []string{"a", "born", "dropped"}) {
		t.Fatalf("%v", groups)
	}
	a := got[0]
	if !slices.Equal(a.Added, []Operation{added}) || !slices.Equal(a.Removed, []Operation{gone}) ||
		!slices.Equal(a.Renamed, []Move{{earlier, later}}) || !slices.Equal(a.Moved, []Move{{from, to}}) {
		t.Errorf("%+v", a)
	}
	if !slices.Equal(got[1].Added, []Operation{added}) || !slices.Equal(got[2].Removed, []Operation{gone}) {
		t.Errorf("%+v", got[1:])
	}
}

func TestSummary(t *testing.T) {
	changes := []Change{{
		Group: "a", Added: []Operation{{"GET", "/x", "x"}}, Removed: []Operation{{"GET", "/y", "y"}},
		Renamed: []Move{{Operation{"GET", "/r", "was"}, Operation{"GET", "/r", "is"}}},
		Moved:   []Move{{Operation{"GET", "/m", "m"}, Operation{"PUT", "/n", "m"}}},
	}}
	got := Summary("1.9.0", "1.10.0", changes)
	for _, part := range []string{"1.9.0", "1.10.0", "### a", "Added", "`GET /x (x)`", "Removed", "`GET /y (y)`",
		"`GET /r`: `was` → `is`", "`m`: `GET /m` → `PUT /n`"} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in\n%s", part, got)
		}
	}
	if strings.Contains(got, "older") {
		t.Errorf("1.10 is newer than 1.9:\n%s", got)
	}
	none := Summary("2.0.0", "1.0.0-SNAPSHOT", nil)
	if !strings.Contains(none, "No operations were added, removed, renamed or moved.") || !strings.Contains(none, "older") {
		t.Errorf("%s", none)
	}
	if first := Summary("", "1.0.0", nil); strings.Contains(first, "older") {
		t.Errorf("%s", first)
	}
}
