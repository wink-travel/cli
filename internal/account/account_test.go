package account

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

const (
	idOne   = "11111111-1111-4111-8111-111111111111"
	idTwo   = "22222222-2222-4222-8222-222222222222"
	idThree = "abcdefab-3333-4333-8333-333333333333"
)

var ctx = context.Background()

// fake answers every request with body, or fails with err, and remembers what was asked.
type fake struct {
	body     string
	err      error
	requests []string
}

func (f *fake) Do(_ context.Context, r api.Request) (*api.Response, error) {
	f.requests = append(f.requests, strings.TrimSuffix(r.Path+"?"+r.Query.Encode(), "?"))
	if f.err != nil {
		return nil, f.err
	}
	return &api.Response{Status: 200, Body: []byte(f.body)}, nil
}

func code(t *testing.T, err error, want int, parts ...string) {
	t.Helper()
	if err == nil || clierr.CodeOf(err) != want {
		t.Fatalf("err = %v, want exit %d", err, want)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("%q does not mention %q", err, part)
		}
	}
}

func TestIsID(t *testing.T) {
	for value, want := range map[string]bool{
		idOne: true, idThree: true, strings.ToUpper(idThree): true,
		"": false, "../x": false, "fake-one": false, idOne + "a": false, idOne[1:]: false,
		"1111111-11111-4111-8111-111111111111": false, "g1111111-1111-4111-8111-111111111111": false,
		idOne + "\n": false,
	} {
		if IsID(value) != want {
			t.Errorf("IsID(%q) = %v", value, !want)
		}
	}
}

func TestListSortsByName(t *testing.T) {
	f := &fake{body: `[{"id":"` + idTwo + `","name":"beta","uniqueId":"b","type":"HOTEL","status":"ACTIVE","bankAccounts":[1]},
		{"id":"` + idThree + `","name":"Alpha"},{"id":"` + idOne + `","name":"alpha"}]`}
	got, err := List(ctx, f, "")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range got {
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, []string{idOne, idThree, idTwo}) {
		t.Errorf("order = %v", ids)
	}
	if got[2] != (Account{ID: idTwo, Name: "beta", UniqueID: "b", Type: "HOTEL", Status: "ACTIVE"}) {
		t.Errorf("%+v", got[2])
	}
	if !slices.Equal(f.requests, []string{"/api/managing-entity/list"}) {
		t.Errorf("asked %v", f.requests)
	}
}

func TestListByType(t *testing.T) {
	f := &fake{body: "[]"}
	got, err := List(ctx, f, "HOTEL")
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("%#v, %v", got, err)
	}
	if !slices.Equal(f.requests, []string{"/api/managing-entity/list?type=HOTEL"}) {
		t.Errorf("asked %v", f.requests)
	}
}

func TestAnUnexpectedAnswerIsAnError(t *testing.T) {
	for _, body := range []string{"{}", "null", "<html></html>", "", `["x"]`, "[] trailing"} {
		_, err := List(ctx, &fake{body: body}, "")
		code(t, err, clierr.General, "not what was expected")
		_, err = Resolve(ctx, &fake{body: body}, "fake name", nil)
		code(t, err, clierr.General, "not what was expected")
	}
	for _, body := range []string{"[]", "null", "{}", `{"name":"x"}`, "<html></html>"} {
		_, _, err := Get(ctx, &fake{body: body}, idOne)
		code(t, err, clierr.General, "not what was expected")
	}
}

func TestGet(t *testing.T) {
	body := `{"id":"` + idOne + `","name":"Fake","version":12345678901234567890}`
	f := &fake{body: body}
	got, raw, err := Get(ctx, f, idOne)
	if err != nil || got.Name != "Fake" || string(raw) != body {
		t.Errorf("%+v, %s, %v", got, raw, err)
	}
	if !slices.Equal(f.requests, []string{"/api/managing-entity/" + idOne}) {
		t.Errorf("asked %v", f.requests)
	}
}

func TestOnlyAUUIDIsPutInAPath(t *testing.T) {
	f := &fake{body: "{}"}
	_, _, err := Get(ctx, f, "../x")
	code(t, err, clierr.General)
	if len(f.requests) != 0 {
		t.Errorf("asked %v", f.requests)
	}
}

func TestAFailedRequestKeepsItsError(t *testing.T) {
	refused := clierr.FromStatus(403, "Forbidden", "no")
	f := &fake{err: refused}
	if _, err := List(ctx, f, ""); !errors.Is(err, refused) {
		t.Error(err)
	}
	if _, _, err := Get(ctx, f, idOne); !errors.Is(err, refused) {
		t.Error(err)
	}
	if _, err := Resolve(ctx, f, "a name", nil); !errors.Is(err, refused) {
		t.Error(err)
	}
}
