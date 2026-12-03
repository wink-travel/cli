package apiargs

import (
	"errors"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func files(contents map[string]string) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		content, ok := contents[name]
		if !ok {
			return nil, errors.New("no such file")
		}
		return []byte(content), nil
	}
}

func parsed(t *testing.T, raw, typed []string) []Field {
	t.Helper()
	fields, err := ParseFields(raw, typed, files(map[string]string{"name": "from a file\n", "-": "from stdin", "x": "no"}))
	if err != nil {
		t.Fatalf("%v %v: %v", raw, typed, err)
	}
	return fields
}

func TestTypedFields(t *testing.T) {
	for value, want := range map[string]string{
		"true": "true", "false": "false", "null": "null", "12": "12", "-1.5e3": "-1.5e3",
		"12345678901234567890": "12345678901234567890", "1e400": "1e400",
		"007": `"007"`, "+1": `"+1"`, "nul": `"nul"`, "-": `"-"`, "1.": `"1."`, "{}": `"{}"`, "[1]": `"[1]"`, "": `""`,
		"1 2": `"1 2"`, " 1": `" 1"`, "@name": `"from a file\n"`, "@-": `"from stdin"`,
	} {
		got := string(Body(parsed(t, nil, []string{"k=" + value})))
		if got != `{"k":`+want+"}" {
			t.Errorf("%q: %s", value, got)
		}
	}
}

func TestRawFieldsAreStrings(t *testing.T) {
	got := string(Body(parsed(t, []string{"n=12", "f=@x", "a=b=c", "h=<&>"}, []string{"b=1"})))
	if got != `{"a":"b=c","b":1,"f":"@x","h":"<&>","n":"12"}` {
		t.Errorf("%s", got)
	}
	if Body(nil) != nil {
		t.Error("a body without fields")
	}
	query := AddTo(map[string][]string{"a": {"0"}}, parsed(t, []string{"a=s"}, []string{"n=null", "f=@name"}))
	if query.Encode() != "a=0&a=s&f=from+a+file%0A&n=null" {
		t.Errorf("%s", query.Encode())
	}
}

func TestRefusedFields(t *testing.T) {
	for _, tt := range []struct{ raw, typed []string }{
		{[]string{"secret-value"}, nil},
		{[]string{"=secret-value"}, nil},
		{[]string{"k=1"}, []string{"k=secret-value"}},
		{[]string{"k=1", "k=2"}, nil},
		{nil, []string{"a=@-", "b=@-"}},
		{nil, []string{"a=@missing"}},
		{nil, []string{"a=@binary"}},
	} {
		_, err := ParseFields(tt.raw, tt.typed, files(map[string]string{"-": "x", "binary": "\xff"}))
		if clierr.CodeOf(err) != clierr.Usage {
			t.Errorf("%v %v: %v", tt.raw, tt.typed, err)
		} else if contains(err.Error(), "secret-value") {
			t.Errorf("the value is quoted: %v", err)
		}
	}
}

// Found by FuzzParseFields: a key or value that is not UTF-8 was rewritten to U+FFFD in the body, so
// two different keys could become one.
func TestParseFieldsRefusesWhatIsNotUTF8(t *testing.T) {
	for _, arg := range []string{"\x9d=1", "k=\xff", "k=\xc3"} {
		for _, typed := range []bool{false, true} {
			var raw, typedArgs []string
			if typed {
				typedArgs = []string{arg}
			} else {
				raw = []string{arg}
			}
			if _, err := ParseFields(raw, typedArgs, nil); err == nil {
				t.Errorf("%q (typed %v) was accepted", arg, typed)
			}
		}
	}
}
