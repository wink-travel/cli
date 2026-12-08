package cmd

import (
	"strings"
	"testing"
)

// A word or an option that does not belong is often part of a value that was not quoted, such as a
// body or a token, so what is typed is not repeated, except where it is a typo of a name that exists.
func TestStrayTextIsNotQuoted(t *testing.T) {
	env := configDir(t, "")
	for _, args := range [][]string{
		{"widgets", fakeSecret},
		{"widgets", "widget", fakeSecret},
		{fakeSecret},
		{"help", fakeSecret},
		{"exit-codes", fakeSecret},
		{"widgets", "options", "--active=" + fakeSecret},
		{"widgets", "echo", `--data{"k":"` + fakeSecret + `"}`},
		{"widgets", "options", "--" + fakeSecret + " x"},
		{"widgets", "options", "-" + fakeSecret},
		{"widgets", "options", "--timeout", fakeSecret},
		{"widgets", "options", "--size", fakeSecret, "--active", fakeSecret},
		{"help", "widgets", fakeSecret},
	} {
		got := runTable(env, args...)
		if got.code != 2 || strings.Contains(got.stderr, fakeSecret) {
			t.Errorf("%v: %+v", args, got)
		}
	}
}

// A help topic that is found, with words after it, is not suggested for itself.
func TestHelpTopicWithExtraWords(t *testing.T) {
	got := runTable(configDir(t, ""), "help", "widgets", "nosuchthing")
	if got.code != 2 || strings.Contains(got.stderr, "did you mean") || !strings.Contains(got.stderr, "unknown help topic") {
		t.Errorf("%+v", got)
	}
}

func TestShorthandValueMistake(t *testing.T) {
	got := runTable(configDir(t, ""), "--help=x")
	if got.code != 2 || !strings.Contains(got.stderr, "--help has a value of the wrong kind") {
		t.Errorf("%+v", got)
	}
}

func TestTyposAreHelped(t *testing.T) {
	env := configDir(t, "")
	for _, c := range []struct {
		args    []string
		mention string
	}{
		{[]string{"widgets", "widgt"}, "widgt"},
		{[]string{"widgets", "widgt"}, "widget"},
		{[]string{"widgets", "options", "--acount", "x"}, "--acount"},
		{[]string{"widgets", "options", "--size"}, "--size"},
		{[]string{"widgets", "options", "--active=maybe"}, "--active"},
		{[]string{"widgets", "options", "--timeout", "soon"}, "--timeout"},
	} {
		got := runTable(env, c.args...)
		if got.code != 2 || !strings.Contains(got.stderr, c.mention) {
			t.Errorf("%v: %+v does not mention %q", c.args, got, c.mention)
		}
	}
}
