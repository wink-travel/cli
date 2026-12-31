package generate

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/specs"
)

const me = "/api/managing-entity/{managingEntityIdentifier}"

func fixtureSpecs(t *testing.T) map[string][]byte {
	t.Helper()
	body, err := os.ReadFile("testdata/widgets.json")
	if err != nil {
		t.Fatal(err)
	}
	return map[string][]byte{"widgets": body}
}

// entry is an operation of the fixture: what every one of them has is filled in.
func entry(resource, verb, id, method, path, short, long string, change func(*operation.Operation)) operation.Operation {
	o := operation.Operation{Group: "widgets", Resource: resource, Verb: verb, ID: id, Method: method, Path: path,
		Short: short, Long: long, Host: operation.API, Account: "managingEntityIdentifier"}
	change(&o)
	return o
}

func fixtureOperations() []operation.Operation {
	widget := operation.Param{Name: "widgetIdentifier", Label: "widget"}
	one := me + "/widget/{widgetIdentifier}"
	onWidget := func(o *operation.Operation) { o.Positional = widget }
	return []operation.Operation{
		entry("", "create", "create-widget", "POST", me+"/widget", "Creates a widget", "Creates a widget.",
			func(o *operation.Operation) { o.Body = operation.RequiredBody }),
		entry("", "import", "import-widgets", "POST", me+"/widget/import", "Imports widgets", "Imports widgets.",
			func(o *operation.Operation) { o.Body = operation.OptionalBody }),
		entry("", "list", "show-widgets", "GET", me+"/widget/list", "Lists the widgets", "Lists the widgets. Newest first.",
			func(*operation.Operation) {}),
		entry("", "remove", "remove-widget", "DELETE", one, "(deprecated) Removes a widget",
			"Deprecated by the platform.\n\nRemoves a widget.",
			func(o *operation.Operation) { o.Positional, o.Deprecated, o.Destructive = widget, true, true }),
		entry("", "search", "search-widgets", "GET", "/api/widget/search", "Finds widgets, e.g. blue ones",
			"Finds widgets, e.g. blue ones. At most 50.",
			func(o *operation.Operation) {
				o.Account, o.IfMatch = "", true
				o.Query = []operation.Query{
					{Name: "q", Label: "q", Kind: operation.Text, Required: true},
					{Name: "size", Label: "size", Kind: operation.Integer},
					{Name: "active", Label: "active", Kind: operation.Boolean},
					{Name: "tags", Label: "tags", Kind: operation.List},
					{Name: "from", Label: "from", Kind: operation.Date},
					{Name: "until", Label: "until", Kind: operation.DateTime},
					{Name: "state", Label: "state", Kind: operation.Text, Values: []string{"OPEN", "CLOSED"}},
					{Name: "ref", Label: "ref", Kind: operation.Text},
				}
			}),
		entry("", "show", "load-widget", "GET", one, "Returns one widget", "Returns one widget.", onWidget),
		entry("", "upload-image", "upload-widget-image", "POST", one+"/image", "Call the operation", "",
			func(o *operation.Operation) { o.Positional, o.Upload, o.Part, o.Parts = widget, true, "files", true }),
		entry("part", "show", "load-widget-part", "GET", one+"/part/{partIdentifier}",
			"Returns one part of a widget", "Returns one part of a widget.", func(o *operation.Operation) {
				o.Positional = operation.Param{Name: "partIdentifier", Label: "part"}
				o.Flags = []operation.Param{widget}
			}),
	}
}

func TestBuildFixture(t *testing.T) {
	got, err := Build(fixtureSpecs(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := fixtureOperations()
	if len(got) != len(want) {
		t.Fatalf("%d operations, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("\ngot  %+v\nwant %+v", got[i], want[i])
		}
	}
}

// doc is a spec of the group "widgets" holding paths, written as JSON members.
func doc(paths string) []byte {
	return []byte(`{"openapi":"3.1.0","servers":[{"url":"https://api.wink.travel"}],"paths":{` + paths + `}}`)
}

// get is a path with one GET of tag Widget; more is further members of the operation.
func get(path, id, more string) string {
	return `"` + path + `":{"get":{"tags":["Widget"],"operationId":"` + id + `"` + more + `}}`
}

func TestBuildRefuses(t *testing.T) {
	override := func(change func(*Override)) []Override {
		o := Override{Group: "widgets", OperationID: "load-a", Method: "GET", Path: "/api/a", Verb: "other"}
		change(&o)
		return []Override{o}
	}
	a := get("/api/a", "load-a", "")
	for name, c := range map[string]struct {
		body      []byte
		overrides []Override
		mentions  string
	}{
		"not json":          {[]byte("{"), nil, "widgets"},
		"no server":         {[]byte(`{"paths":{` + a + `}}`), nil, "server"},
		"unknown server":    {[]byte(`{"servers":[{"url":"https://example.com"}],"paths":{` + a + `}}`), nil, "example.com"},
		"own server":        {doc(get("/api/a", "load-a", `,"servers":[{"url":"https://example.com"}]`)), nil, "load-a"},
		"shared ref":        {doc(`"/api/a":{"$ref":"#/x"}`), nil, "/api/a"},
		"one name":          {doc(a + "," + get("/api/b", "load-a_1", "")), nil, "load-a_1"},
		"command and group": {doc(`"/api/a":{"get":{"tags":["Widgets Part"],"operationId":"do"}},` + get("/api/b", "load-b", "")), override(func(o *Override) { o.OperationID, o.Path, o.Resource, o.Verb = "load-b", "/api/b", "widgets", "part" }), "part"},
		"no tag":            {doc(`"/api/a":{"get":{"operationId":"load-a"}}`), nil, "load-a"},
		"no id":             {doc(`"/api/a":{"get":{"tags":["Widget"]}}`), nil, "/api/a"},
		"reserved flag":     {doc(get("/api/a/{envIdentifier}/b/{c}", "load-a", "")), nil, "env"},
		"label twice":       {doc(get("/api/{a}/{aIdentifier}/b/{c}", "load-a", "")), nil, "load-a"},
		"same name twice":   {doc(get("/api/{a}/{a}", "load-a", "")), nil, "load-a"},
		"empty label":       {doc(get("/api/a/{}", "load-a", "")), nil, "load-a"},
		"part of a segment": {doc(get("/api/a-{b}", "load-a", "")), nil, "load-a"},
		"odd character":     {doc(get("/api/a b", "load-a", "")), nil, "load-a"},
		"unknown account":   {doc(get("/api/other/{managingEntityIdentifier}", "load-a", "")), nil, "load-a"},
		"new invitation":    {doc(get("/api/manager/invite/{managingEntityIdentifier}/see", "load-a", "")), nil, "load-a"},
		"required header":   {doc(get("/api/a", "load-a", `,"parameters":[{"name":"X","in":"header","required":true}]`)), nil, "load-a"},
		"required cookie":   {doc(get("/api/a", "load-a", `,"parameters":[{"name":"X","in":"cookie","required":true}]`)), nil, "load-a"},
		"parameter ref":     {doc(get("/api/a", "load-a", `,"parameters":[{"$ref":"#/x"}]`)), nil, "load-a"},
		"body ref":          {doc(get("/api/a", "load-a", `,"requestBody":{"$ref":"#/x"}`)), nil, "load-a"},
		"override gone":     {doc(a), override(func(o *Override) { o.OperationID = "load-z" }), "load-z"},
		"override method":   {doc(a), override(func(o *Override) { o.Method = "PUT" }), "load-a"},
		"override path":     {doc(a), override(func(o *Override) { o.Path = "/api/z" }), "load-a"},
		"override shape":    {doc(a), override(func(o *Override) { o.Verb = "Bad Verb" }), "Bad Verb"},
		"override twice":    {doc(a), append(override(func(*Override) {}), override(func(*Override) {})...), "load-a"},
		"unnamed":           {doc(`"/api/a":{"get":{"tags":["Widget"],"operationId":"_1"}}`), nil, "_1"},
	} {
		_, err := Build(map[string][]byte{"widgets": c.body}, c.overrides)
		if err == nil || !strings.Contains(err.Error(), c.mentions) {
			t.Errorf("%s: %v does not mention %q", name, err, c.mentions)
		}
	}
	if _, err := Build(map[string][]byte{"auth": doc(a)}, nil); err == nil || !strings.Contains(err.Error(), "auth") {
		t.Errorf("a group named like a command: %v", err)
	}
}

// Parameters of the path and of the operation both count.
func TestBuildPathItemParameters(t *testing.T) {
	body := doc(`"/api/a":{"parameters":[{"name":"q","in":"query","required":true,"schema":{"type":"string"}}],"x-note":1,"get":{"tags":["Widget"],"operationId":"load-a"}},"x-other":1`)
	got, err := Build(map[string][]byte{"widgets": body}, nil)
	if err != nil || len(got) != 1 || len(got[0].Query) != 1 {
		t.Errorf("%+v, %v", got, err)
	}
}

// acceptReviewed lists accept-manager-invite as looked at: these tests are about its account, not its name.
var acceptReviewed = Marks{Reviewed: []Mark{{Group: "settings", OperationID: "accept-manager-invite", Method: "POST",
	Path: "/api/manager/invite/{managingEntityIdentifier}/accept"}}}

func TestAccountExceptions(t *testing.T) {
	invite := "/api/manager/invite/{managingEntityIdentifier}"
	body := doc(`"` + me + `":{"delete":{"tags":["Managing Entity"],"operationId":"remove-managing-entity"}},` +
		`"` + invite + `/accept":{"post":{"tags":["Manager"],"operationId":"accept-manager-invite"}},` +
		`"` + invite + `/reject":{"delete":{"tags":["Manager"],"operationId":"reject-invite"}}`)
	got, err := BuildWith(map[string][]byte{"settings": body}, nil, acceptReviewed)
	if err != nil || len(got) != 3 {
		t.Fatalf("%+v, %v", got, err)
	}
	want := operation.Param{Name: "managingEntityIdentifier", Label: "account-id"}
	for _, o := range got {
		if o.Account != "" || !o.PositionalIsAccount || o.Positional != want {
			t.Errorf("%+v", o)
		}
	}
}

// api.wink.travel publishes the channel manager under /supply, and the account there is the one in force too.
func TestAccountInForceUnderSupply(t *testing.T) {
	path := "/supply/managing-entity/{managingEntityIdentifier}/channel-manager/ping"
	got, err := Build(map[string][]byte{"channel-manager": doc(get(path, "ping", ""))}, nil)
	if err != nil || len(got) != 1 || got[0].Account != "managingEntityIdentifier" {
		t.Errorf("%+v, %v", got, err)
	}
}

// A spec that moves one of these operations must not quietly hand it the account in force.
func TestAccountExceptionGone(t *testing.T) {
	invite := "/api/manager/invite/{managingEntityIdentifier}"
	body := doc(`"` + me + `/remove":{"delete":{"tags":["Managing Entity"],"operationId":"remove-managing-entity"}},` +
		`"` + invite + `/accept":{"post":{"tags":["Manager"],"operationId":"accept-manager-invite"}},` +
		`"` + invite + `/reject":{"delete":{"tags":["Manager"],"operationId":"reject-invite"}}`)
	_, err := BuildWith(map[string][]byte{"settings": body}, nil, acceptReviewed)
	if err == nil || !strings.Contains(err.Error(), "DELETE "+me+" is gone") {
		t.Errorf("%v", err)
	}
}

// A resource that an override gives is taken as it is, so that it can tell two commands apart. Only
// the group's own name is left out.
func TestOverrideResourceIsKept(t *testing.T) {
	for given, want := range map[string]string{"widget-thing": "widget-thing", "widget": "widget", "widgets": ""} {
		override := []Override{{Group: "widgets", OperationID: "load-a", Method: "GET", Path: "/api/a", Resource: given}}
		got, err := Build(map[string][]byte{"widgets": doc(get("/api/a", "load-a", ""))}, override)
		if err != nil || len(got) != 1 || got[0].Resource != want {
			t.Errorf("%s: %+v, %v; want %q", given, got, err, want)
		}
	}
}

// --data is an option of every command with a body, so a path argument cannot be one too: the
// command tree would not even be built.
func TestPathArgumentNamedData(t *testing.T) {
	body := `,"requestBody":{"content":{"application/json":{}}}`
	_, err := Build(map[string][]byte{"widgets": doc(get("/api/a/{data}/b/{c}", "load-a", body))}, nil)
	if err == nil || !strings.Contains(err.Error(), "load-a") || !strings.Contains(err.Error(), "data") {
		t.Errorf("%v", err)
	}
}

// An operation that fails another check is still there: nothing says it is gone.
func TestFailureIsNotAbsence(t *testing.T) {
	needsHeader := `,"parameters":[{"name":"X","in":"header","required":true}]`
	override := []Override{{Group: "widgets", OperationID: "load-a", Method: "GET", Path: "/api/a", Verb: "other"}}
	_, err := Build(map[string][]byte{"widgets": doc(get("/api/a", "load-a", needsHeader))}, override)
	if err == nil || !strings.Contains(err.Error(), "load-a") || strings.Contains(err.Error(), "gone") {
		t.Errorf("an override: %v", err)
	}
	invite := "/api/manager/invite/{managingEntityIdentifier}"
	body := doc(`"` + me + `":{"delete":{"tags":["Managing Entity"],"operationId":"remove-managing-entity"` + needsHeader + `}},` +
		`"` + invite + `/accept":{"post":{"tags":["Manager"],"operationId":"accept-manager-invite"}},` +
		`"` + invite + `/reject":{"delete":{"tags":["Manager"],"operationId":"reject-invite"}}`)
	_, err = BuildWith(map[string][]byte{"settings": body}, nil, acceptReviewed)
	if err == nil || strings.Contains(err.Error(), "gone") {
		t.Errorf("an account exception: %v", err)
	}
}

// The committed specs give every operation exactly one command, with the committed names.
func TestBuildCommittedSpecs(t *testing.T) {
	_, loaded, err := specs.Load("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	bodies, total := map[string][]byte{}, 0
	for group, spec := range loaded {
		if bodies[group], err = os.ReadFile("../../specs/" + group + ".json"); err != nil { //nolint:gosec // The committed specs.
			t.Fatal(err)
		}
		total += len(spec.Operations)
	}
	overrides, err := parseOverrides(committedOverrides)
	if err != nil {
		t.Fatal(err)
	}
	marks, err := parseMarks(committedMarks)
	if err != nil {
		t.Fatal(err)
	}
	got, err := BuildWith(bodies, overrides, marks)
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, m := range marks.Destructive {
		listed[m.Group+" "+m.OperationID] = true
	}
	destructive := 0
	places, names, refused, options, withBody := map[string]bool{}, map[string]string{}, 0, 0, 0
	var given []string
	for _, o := range got {
		if o.PositionalIsAccount {
			given = append(given, strings.TrimSpace(o.Group+" "+o.Resource+" "+o.Verb))
		}
		places[o.Group+" "+o.Method+" "+o.Path] = true
		names[o.Group+" "+o.ID] = o.Verb
		// Every DELETE asks, and so does every listed operation: nothing else.
		if o.Destructive != (o.Method == "DELETE" || listed[o.Group+" "+o.ID]) {
			t.Errorf("%s %s: destructive is %v", o.Group, o.ID, o.Destructive)
		}
		if o.Destructive {
			destructive++
		}
		if o.Upload && o.Body != operation.NoBody {
			t.Errorf("%s: an upload with a JSON body", o.ID)
		}
		for _, q := range o.Query {
			options++
			if q.Label == "" || q.Kind == "" {
				t.Errorf("%s: %+v", o.ID, q)
			}
		}
		if o.Body != operation.NoBody {
			withBody++
		}
		if o.Upload {
			refused++
		}
	}
	if len(got) != total || len(places) != total {
		t.Errorf("%d commands for %d places of %d operations", len(got), len(places), total)
	}
	for _, o := range overrides {
		if o.Verb != "" && names[o.Group+" "+o.OperationID] != o.Verb {
			t.Errorf("%s %s is not %q", o.Group, o.OperationID, o.Verb)
		}
	}
	want := []string{"settings manager accept-invite", "settings manager reject-invite", "settings managing-entity remove"}
	if !slices.Equal(given, want) {
		t.Errorf("commands that are given their account: %v, want %v", given, want)
	}
	// Expected today: 562 operations, 102 options, 290 with a body, 10 uploads. Not asserted, so that
	// a spec update does not break the test.
	t.Logf("%d operations, %d options, %d with a JSON body, %d uploads, %d destructive", total, options, withBody, refused, destructive)
}
