package skillkit

import (
	"reflect"
	"testing"
)

func TestExtractExamples(t *testing.T) {
	fence := "```"
	tests := []struct {
		name string
		md   string
		want []Example
	}{
		{"plain", fence + "bash\nwink account list\n" + fence + "\n", []Example{{"f.md", 2, []string{"account", "list"}}}},
		{"dollar prefix", fence + "console\n$ wink status\n" + fence, []Example{{"f.md", 2, []string{"status"}}}},
		{"env assignment", fence + "sh\nWINK_ACCOUNT=x wink account get\n" + fence, []Example{{"f.md", 2, []string{"account", "get"}}}},
		{"continuation", fence + "shell\nwink skills install \\\n  --client all \\\n  --scope project\n" + fence,
			[]Example{{"f.md", 2, []string{"skills", "install", "--client", "all", "--scope", "project"}}}},
		{"pipe", fence + "bash\nwink webhooks list | jq .\n" + fence, []Example{{"f.md", 2, []string{"webhooks", "list"}}}},
		{"and", fence + "bash\nwink status && echo ok\n" + fence, []Example{{"f.md", 2, []string{"status"}}}},
		{"or and semicolon", fence + "bash\nwink a || b\nwink c; d\n" + fence, []Example{{"f.md", 2, []string{"a"}}, {"f.md", 3, []string{"c"}}}},
		{"redirect", fence + "bash\nwink commands > out.json\nwink x < in\n" + fence, []Example{{"f.md", 2, []string{"commands"}}, {"f.md", 3, []string{"x"}}}},
		{"quoted", fence + "bash\nwink commands --search \"two words\" --x 'a b'\n" + fence,
			[]Example{{"f.md", 2, []string{"commands", "--search", "two words", "--x", "a b"}}}},
		{"escape", fence + "bash\nwink commands a\\ b\n" + fence, []Example{{"f.md", 2, []string{"commands", "a b"}}}},
		{"placeholder", fence + "bash\nwink account get <id> --jq .a\n" + fence, []Example{{"f.md", 2, []string{"account", "get", "<id>", "--jq", ".a"}}}},
		{"comment", fence + "bash\nwink account list # my accounts\nwink a b#c\n" + fence, []Example{{"f.md", 2, []string{"account", "list"}}, {"f.md", 3, []string{"a", "b#c"}}}},
		{"tilde fence", "~~~bash\nwink a\n~~~\n", []Example{{"f.md", 2, []string{"a"}}}},
		{"tilde fence is not closed by backticks", "~~~bash\nwink a\n" + fence + "\nwink b\n~~~\nwink c\n", []Example{{"f.md", 2, []string{"a"}}, {"f.md", 4, []string{"b"}}}},
		{"backtick fence is not closed by tildes", fence + "bash\nwink a\n~~~\nwink b\n" + fence + "\nwink c\n", []Example{{"f.md", 2, []string{"a"}}, {"f.md", 4, []string{"b"}}}},
		{"text block ignored", fence + "text\nwink nope\n" + fence, nil},
		{"untagged block ignored", fence + "\nwink nope\n" + fence, nil},
		{"prose ignored", "wink is great\n\nwink account list\n", nil},
		{"non wink lines ignored", fence + "bash\nls -l\nwinkle x\n" + fence, nil},
		{"line numbers", "# t\n\ntext\n" + fence + "bash\n# c\nwink a\n" + fence + "\n" + fence + "sh\nwink b\n" + fence, []Example{{"f.md", 6, []string{"a"}}, {"f.md", 9, []string{"b"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractExamples("f.md", []byte(tc.md))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}
