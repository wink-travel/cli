package generate

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

// op is an operation of the group widgets with the given method, id and path.
func op(method, id, path string) string {
	return `"` + path + `":{"` + strings.ToLower(method) + `":{"tags":["Widget"],"operationId":"` + id + `"}}`
}

func specOf(ops ...string) map[string][]byte {
	return map[string][]byte{"widgets": doc(strings.Join(ops, ","))}
}

func buildWith(t *testing.T, specs map[string][]byte, marks Marks) []operation.Operation {
	t.Helper()
	got, err := BuildWith(specs, nil, marks)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mark(id, method, path string) Mark {
	return Mark{Group: "widgets", OperationID: id, Method: method, Path: path}
}

func TestMarksDeleteIsDestructive(t *testing.T) {
	got := buildWith(t, specOf(op("DELETE", "remove-a", "/api/a"), op("GET", "show-b", "/api/b")), Marks{})
	if len(got) != 2 || !got[0].Destructive && got[0].Method == "DELETE" || got[1].Destructive && got[1].Method == "GET" {
		t.Errorf("%+v", got)
	}
	for _, o := range got {
		if o.Destructive != (o.Method == "DELETE") {
			t.Errorf("%s %s: %v", o.Method, o.ID, o.Destructive)
		}
	}
}

func TestMarksListed(t *testing.T) {
	specs := specOf(op("PATCH", "update-a", "/api/a"), op("PATCH", "update-b", "/api/b"))
	got := buildWith(t, specs, Marks{Destructive: []Mark{mark("update-a", "PATCH", "/api/a")}})
	for _, o := range got {
		if o.Destructive != (o.ID == "update-a") {
			t.Errorf("%s: %v", o.ID, o.Destructive)
		}
	}
}

func TestMarksFail(t *testing.T) {
	cancel := op("PATCH", "cancel-thing", "/api/c")
	for name, c := range map[string]struct {
		specs    map[string][]byte
		marks    Marks
		mentions string
	}{
		"gone":            {specOf(cancel), Marks{Destructive: []Mark{mark("cancel-thing", "PATCH", "/api/c"), mark("gone-x", "PATCH", "/api/g")}}, "gone-x"},
		"method moved":    {specOf(cancel), Marks{Destructive: []Mark{mark("cancel-thing", "PUT", "/api/c")}}, "cancel-thing"},
		"path moved":      {specOf(cancel), Marks{Reviewed: []Mark{mark("cancel-thing", "PATCH", "/api/other")}}, "cancel-thing"},
		"a delete":        {specOf(op("DELETE", "remove-a", "/api/a")), Marks{Destructive: []Mark{mark("remove-a", "DELETE", "/api/a")}}, "remove-a"},
		"a delete is not": {specOf(op("DELETE", "remove-a", "/api/a")), Marks{Reviewed: []Mark{mark("remove-a", "DELETE", "/api/a")}}, "remove-a"},
		"in both":         {specOf(cancel), Marks{Destructive: []Mark{mark("cancel-thing", "PATCH", "/api/c")}, Reviewed: []Mark{mark("cancel-thing", "PATCH", "/api/c")}}, "cancel-thing"},
		"cancel":          {specOf(cancel), Marks{}, "cancel-thing"},
		"refund":          {specOf(op("POST", "request-refund-now", "/api/r")), Marks{}, "request-refund-now"},
		"rotate":          {specOf(op("POST", "rotate-secret", "/api/s")), Marks{}, "rotate-secret"},
		"redeliver":       {specOf(op("POST", "redeliver-dead", "/api/d")), Marks{}, "redeliver-dead"},
		"replace":         {specOf(op("PUT", "replace-things", "/api/t")), Marks{}, "replace-things"},
		"remove by patch": {specOf(op("PATCH", "remove-link", "/api/l")), Marks{}, "remove-link"},
		"twice":           {specOf(cancel), Marks{Destructive: []Mark{mark("cancel-thing", "PATCH", "/api/c"), mark("cancel-thing", "PATCH", "/api/c")}}, "twice"},
		"twice reviewed":  {specOf(cancel), Marks{Reviewed: []Mark{mark("cancel-thing", "PATCH", "/api/c"), mark("cancel-thing", "PATCH", "/api/c")}}, "twice"},
	} {
		_, err := BuildWith(c.specs, nil, c.marks)
		if err == nil || !strings.Contains(err.Error(), c.mentions) {
			t.Errorf("%s: %v does not mention %q", name, err, c.mentions)
		}
	}
}

// opTagged is an operation whose tag, and so whose resource, is given.
func opTagged(method, id, path, tag string) string {
	return `"` + path + `":{"` + strings.ToLower(method) + `":{"tags":["` + tag + `"],"operationId":"` + id + `"}}`
}

// The word that sounds like harm may be in the resource, the id or the path, or be inflected: a
// check of the verb alone would let it pass.
func TestMarksSoundsAnywhere(t *testing.T) {
	for name, c := range map[string]struct{ spec, mentions string }{
		"resource":   {opTagged("POST", "initiate-now", "/api/p", "Withdrawal"), "initiate-now"},
		"refund":     {opTagged("POST", "create-it", "/api/r", "Refund"), "create-it"},
		"inflected":  {op("POST", "request-cancellation", "/api/c"), "request-cancellation"},
		"plural":     {opTagged("POST", "make-them", "/api/c", "Booking Refunds"), "make-them"},
		"deactivate": {op("PATCH", "deactivate-key", "/api/k"), "deactivate-key"},
		"path":       {op("POST", "send-it", "/api/x/payout/send"), "send-it"},
		"grant":      {op("PATCH", "update-grants", "/api/g"), "update-grants"},
		"invite":     {op("PATCH", "send-an-invite", "/api/i"), "send-an-invite"},
		"checkout":   {op("POST", "start-it", "/api/checkout"), "start-it"},
		"charge":     {op("POST", "make-it", "/api/charges"), "make-it"},
		"toggle":     {op("PATCH", "toggle-rate", "/api/t"), "toggle-rate"},
		"active":     {op("PATCH", "patch-room-active", "/api/room/active"), "patch-room-active"},
		"pay":        {op("POST", "send-it", "/api/x/pay"), "send-it"},
	} {
		_, err := BuildWith(specOf(c.spec), nil, Marks{})
		if err == nil || !strings.Contains(err.Error(), c.mentions) {
			t.Errorf("%s: %v does not mention %q", name, err, c.mentions)
		}
	}
	// What is not about harm passes, also with a word that only looks like one.
	for _, ok := range []string{op("POST", "create-booking", "/api/b"), op("PATCH", "update-note", "/api/n"), op("PUT", "reorder-list", "/api/l"), op("POST", "create-it", "/api/payment/card"), op("PATCH", "update-it", "/api/activity/x")} {
		if _, err := BuildWith(specOf(ok), nil, Marks{}); err != nil {
			t.Errorf("%v", err)
		}
	}
}

// A read cannot do harm, whatever its verb: a preview of a refund needs no decision.
func TestMarksReadsNeedNone(t *testing.T) {
	got := buildWith(t, specOf(op("GET", "preview-refund", "/api/p")), Marks{})
	if len(got) != 1 || got[0].Destructive {
		t.Errorf("%+v", got)
	}
}

func TestMarksReviewedPasses(t *testing.T) {
	got := buildWith(t, specOf(op("POST", "redeliver-one", "/api/d")), Marks{Reviewed: []Mark{mark("redeliver-one", "POST", "/api/d")}})
	if len(got) != 1 || got[0].Destructive {
		t.Errorf("%+v", got)
	}
}

func TestParseMarks(t *testing.T) {
	got, err := parseMarks([]byte("destructive:\n  - {group: g, operationId: i, method: PATCH, path: /api/a}\nreviewed:\n  - {group: g, operationId: j, method: POST, path: /api/b}\n"))
	if err != nil || len(got.Destructive) != 1 || len(got.Reviewed) != 1 || got.Destructive[0].OperationID != "i" {
		t.Errorf("%+v, %v", got, err)
	}
	for _, bad := range []string{
		"destructive:\n  - {group: g, operationId: i, method: PATCH}\n",
		"destructive:\n  - {group: g, operationId: i, method: PATCH, path: /a, why: x}\n",
		"other: []\n",
	} {
		if _, err := parseMarks([]byte(bad)); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
	if got, err := parseMarks([]byte("# none\n")); err != nil || len(got.Destructive)+len(got.Reviewed) != 0 {
		t.Errorf("%+v, %v", got, err)
	}
}
