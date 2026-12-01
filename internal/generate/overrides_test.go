package generate

import "testing"

func TestParseOverrides(t *testing.T) {
	got, err := parseOverrides([]byte("- {group: g, operationId: i, method: GET, path: /api/a, resource: r, verb: v}\n"))
	want := Override{Group: "g", OperationID: "i", Method: "GET", Path: "/api/a", Resource: "r", Verb: "v"}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err := parseOverrides([]byte("# none\n")); err != nil || len(got) != 0 {
		t.Errorf("an empty file: %+v, %v", got, err)
	}
	for _, bad := range []string{
		"- {group: g, operationId: i, method: GET, path: /api/a}\n",
		"- {group: g, operationId: i, path: /api/a, verb: v}\n",
		"- {group: g, operationId: i, method: GET, path: /api/a, verb: v, extra: x}\n",
		"group: g\n",
	} {
		if _, err := parseOverrides([]byte(bad)); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
}
