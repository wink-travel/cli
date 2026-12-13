// Package catalog describes the wink commands in a form that a program can read: a list of them with
// what each does, and a JSON Schema for the input and the output of one. It is built from the command
// tree and the table of platform operations, so that it cannot drift from the commands.
package catalog

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Entry is one command in the list.
type Entry struct {
	// Command is the words that run it after "wink", such as "extranet activity create".
	Command string `json:"command"`
	// Group is the first word of Command.
	Group       string `json:"group"`
	Description string `json:"description"`
	// AccountScoped is set for a command that acts on one account: the one in force, or the one it is given.
	AccountScoped bool `json:"accountScoped"`
	// Destructive is set for a command that asks before it is sent.
	Destructive bool `json:"destructive"`
	// Method and Path are what the command calls, and are left out for a command that calls nothing
	// fixed.
	Method string `json:"method,omitempty"`
	Path   string `json:"path,omitempty"`
	// MCPTools are the tools of the MCP servers that the command replaces.
	MCPTools []string `json:"mcpTool,omitempty"`
	// Example is the command line with what it must be given. Only a lookup by tool fills it.
	Example string `json:"example,omitempty"`
}

// OfTool returns the entries that replace an MCP tool. It returns a new slice.
func OfTool(entries []Entry, tool string) []Entry {
	return slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool { return !slices.Contains(e.MCPTools, tool) })
}

// InGroup returns the entries of one group, in their order. It returns a new slice.
func InGroup(entries []Entry, group string) []Entry {
	return slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool { return e.Group != group })
}

// Groups returns the groups that the entries have, sorted.
func Groups(entries []Entry) []string {
	var groups []string
	for _, e := range entries {
		groups = append(groups, e.Group)
	}
	slices.Sort(groups)
	return slices.Compact(groups)
}

// filler are the words of a question that say nothing about which command is meant.
var filler = map[string]bool{"a": true, "an": true, "the": true, "of": true, "to": true, "for": true, "in": true,
	"on": true, "my": true, "and": true, "or": true, "with": true, "i": true, "how": true, "do": true}

// The weights of a match: a whole word of the command, the start of one, a part of the command, a whole
// word of the description, a part of it. Matching every word asked for outweighs all of them.
const (
	wholeWord   = 10
	wordStart   = 6
	inCommand   = 4
	inDescWord  = 3
	inDesc      = 1
	allWordsHit = 20
)

// Search ranks the entries that match the words of a question on the names and the descriptions, best
// first, and leaves out those that match none. The entries are not changed.
func Search(entries []Entry, query string) []Entry {
	tokens := tokensOf(query)
	if len(tokens) == 0 {
		return nil
	}
	type scored struct {
		entry Entry
		score int
	}
	var hits []scored
	for _, e := range entries {
		if score := scoreOf(e, tokens); score > 0 {
			hits = append(hits, scored{e, score})
		}
	}
	slices.SortStableFunc(hits, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.entry.Command, b.entry.Command))
	})
	found := make([]Entry, len(hits))
	for i, h := range hits {
		found[i] = h.entry
	}
	return found
}

func tokensOf(text string) []string {
	var tokens []string
	for _, w := range splitWords(text) {
		if !filler[w] {
			tokens = append(tokens, w)
		}
	}
	return tokens
}

func splitWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// stem drops a plural, so that "bookings" finds "booking".
func stem(word string) string {
	if len(word) > 3 {
		return strings.TrimSuffix(word, "s")
	}
	return word
}

func scoreOf(e Entry, tokens []string) int {
	command := splitWords(e.Command)
	whole := strings.Join(command, " ")
	description := splitWords(e.Description)
	score, hit := 0, 0
	for _, t := range tokens {
		best := 0
		for _, form := range []string{t, stem(t)} {
			best = max(best, weigh(form, command, whole, description, e.Description))
		}
		if best > 0 {
			hit++
		}
		score += best
	}
	if hit == len(tokens) {
		score += allWordsHit
	}
	return score
}

// shortWord is the length under which a word only matches a whole word: "id" is no part of "provide".
const shortWord = 3

func weigh(form string, command []string, whole string, description []string, text string) int {
	partial := len(form) >= shortWord
	switch {
	case slices.Contains(command, form):
		return wholeWord
	case partial && slices.ContainsFunc(command, func(w string) bool { return strings.HasPrefix(w, form) }):
		return wordStart
	case partial && strings.Contains(whole, form):
		return inCommand
	case slices.Contains(description, form):
		return inDescWord
	case partial && strings.Contains(strings.ToLower(text), form):
		return inDesc
	}
	return 0
}

// BestMatch returns the entry that matches every word of the query best, or false when none matches them all.
func BestMatch(entries []Entry, query string) (Entry, bool) {
	tokens := tokensOf(query)
	found := Search(entries, query)
	if len(found) == 0 || scoreOf(found[0], tokens) < allWordsHit {
		return Entry{}, false
	}
	return found[0], true
}
