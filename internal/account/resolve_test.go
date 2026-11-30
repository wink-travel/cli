package account

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

// entry is one account as the platform lists it.
func entry(id, name, uniqueID string) string {
	return `{"id":"` + id + `","name":"` + name + `","uniqueId":"` + uniqueID + `","type":"HOTEL","status":"ACTIVE"}`
}

func listing() *fake {
	return &fake{body: "[" + entry(idOne, "Fake Hotel One", "fake-one") + "," + entry(idThree, "Fake Hôtel Three", "fake-three") + "]"}
}

func TestResolveByEachName(t *testing.T) {
	for value, want := range map[string]string{
		"Fake Hotel One": idOne, "fake hotel one": idOne, "fake-one": idOne, "FAKE-ONE": idOne,
		"FAKE HÔTEL THREE": idThree,
	} {
		got, err := Resolve(ctx, listing(), value, nil)
		if err != nil || got != want {
			t.Errorf("%q = %q, %v", value, got, err)
		}
	}
}

func TestResolveSendsNothingForAUUID(t *testing.T) {
	f := &fake{body: "[]"}
	got, err := Resolve(ctx, f, idTwo, nil)
	if err != nil || got != idTwo || len(f.requests) != 0 {
		t.Errorf("%q, %v, %v", got, err, f.requests)
	}
}

func TestResolveFindsNothing(t *testing.T) {
	for _, value := range []string{"Fake Hotel", " fake-one", "nobody"} {
		_, err := Resolve(ctx, listing(), value, nil)
		code(t, err, clierr.NotFound, "wink account list")
	}
}

func TestResolveSkipsAnIDThatIsNoUUID(t *testing.T) {
	f := &fake{body: "[" + entry("../x", "Odd", "odd") + "," + entry("", "Nameless", "none") + "]"}
	for _, value := range []string{"Odd", "../x", "Nameless"} {
		_, err := Resolve(ctx, f, value, nil)
		code(t, err, clierr.NotFound)
	}
	if slices.ContainsFunc(f.requests, func(r string) bool { return r != "/api/managing-entity/list" }) {
		t.Errorf("asked %v", f.requests)
	}
}

func ambiguous() []string {
	return []string{
		"[" + entry(idOne, "Twin", "a") + "," + entry(idTwo, "twin", "b") + "]",
		"[" + entry(idOne, "Other", "twin") + "," + entry(idTwo, "Twin", "b") + "]",
	}
}

func TestResolveDoesNotGuess(t *testing.T) {
	for _, body := range ambiguous() {
		_, err := Resolve(ctx, &fake{body: body}, "twin", nil)
		code(t, err, clierr.Usage, "twin")
		var typed *clierr.Error
		if !errors.As(err, &typed) || len(typed.Fields) != 2 || typed.Fields[idOne] == "" || typed.Fields[idTwo] == "" {
			t.Errorf("fields = %+v", typed)
		}
	}
	_, err := Resolve(ctx, &fake{body: ambiguous()[0]}, "twin", nil)
	var typed *clierr.Error
	if errors.As(err, &typed); typed.Fields[idTwo] != "twin (b, HOTEL, ACTIVE)" {
		t.Errorf("candidate = %q", typed.Fields[idTwo])
	}
}

func TestResolveLetsThePersonChoose(t *testing.T) {
	for _, body := range ambiguous() {
		var offered []string
		got, err := Resolve(ctx, &fake{body: body}, "twin", func(_ context.Context, accounts []Account) (Account, error) {
			for _, a := range accounts {
				offered = append(offered, a.ID)
			}
			return accounts[1], nil
		})
		slices.Sort(offered)
		if err != nil || !slices.Equal(offered, []string{idOne, idTwo}) || got == "" {
			t.Errorf("%q, %v, %v", got, offered, err)
		}
	}
	gone := errors.New("gone")
	_, err := Resolve(ctx, &fake{body: ambiguous()[0]}, "twin", func(context.Context, []Account) (Account, error) { return Account{}, gone })
	if !errors.Is(err, gone) {
		t.Error(err)
	}
}

func TestTheSameAccountTwiceIsNotAmbiguous(t *testing.T) {
	f := &fake{body: "[" + entry(idOne, "Same", "same") + "," + entry(idOne, "Same", "same") + "]"}
	got, err := Resolve(ctx, f, "same", nil)
	if err != nil || got != idOne {
		t.Errorf("%q, %v", got, err)
	}
}
