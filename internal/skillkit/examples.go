package skillkit

import (
	"regexp"
	"strings"
)

// Example is one `wink` invocation found in a skill's Markdown.
type Example struct {
	File  string
	Line  int      // 1-based line of the first physical line
	Words []string // the words after `wink`
}

var (
	shellInfo = map[string]bool{"bash": true, "sh": true, "shell": true, "console": true}
	envWord   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
)

// ExtractExamples returns the `wink` commands in the shell-tagged fenced
// blocks of md. Prose and blocks tagged otherwise are ignored.
func ExtractExamples(file string, md []byte) []Example {
	var out []Example
	lines := strings.Split(string(md), "\n")
	inFence, shell := false, false
	var fenceChar byte
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if c, ok := fenceStart(trimmed); ok && (!inFence || c == fenceChar) {
			if inFence {
				inFence, shell = false, false
			} else {
				info := strings.Fields(strings.TrimLeft(trimmed, string(c)))
				inFence, shell, fenceChar = true, len(info) > 0 && shellInfo[info[0]], c
			}
			continue
		}
		if !inFence || !shell {
			continue
		}
		start := i
		logical := trimmed
		for strings.HasSuffix(logical, "\\") && i+1 < len(lines) {
			if _, ok := fenceStart(strings.TrimSpace(lines[i+1])); ok {
				break
			}
			i++
			logical = strings.TrimSuffix(logical, "\\") + " " + strings.TrimSpace(lines[i])
		}
		if words, ok := winkWords(logical); ok {
			out = append(out, Example{File: file, Line: start + 1, Words: words})
		}
	}
	return out
}

// fenceStart reports whether a trimmed line opens or closes a fenced block, and with which character.
func fenceStart(trimmed string) (byte, bool) {
	for _, fence := range []string{"```", "~~~"} {
		if strings.HasPrefix(trimmed, fence) {
			return fence[0], true
		}
	}
	return 0, false
}

// winkWords returns the words after `wink` when the line is a wink command.
func winkWords(line string) ([]string, bool) {
	line = strings.TrimPrefix(line, "$ ")
	words := tokenize(line)
	for len(words) > 0 && envWord.MatchString(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 || words[0] != "wink" {
		return nil, false
	}
	return words[1:], true
}

// tokenize splits a shell line into words, honouring quotes and backslash
// escapes, and stops at the first unquoted control operator or redirection.
// A word that begins with < and closes with > is a placeholder, not a redirect.
func tokenize(s string) []string {
	var words []string
	var cur strings.Builder
	inWord := false
	flush := func() {
		if inWord {
			words = append(words, cur.String())
			cur.Reset()
			inWord = false
		}
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == '\'':
			inWord = true
			for i++; i < len(rs) && rs[i] != '\''; i++ {
				cur.WriteRune(rs[i])
			}
		case c == '"':
			inWord = true
			for i++; i < len(rs) && rs[i] != '"'; i++ {
				if rs[i] == '\\' && i+1 < len(rs) && strings.ContainsRune("\"\\$`", rs[i+1]) {
					i++
				}
				cur.WriteRune(rs[i])
			}
		case c == '\\' && i+1 < len(rs):
			i++
			inWord = true
			cur.WriteRune(rs[i])
		case c == ' ' || c == '\t':
			flush()
		case c == '#' && !inWord:
			return words
		case c == '<' && !inWord && placeholderEnd(rs, i) > 0:
			end := placeholderEnd(rs, i)
			inWord = true
			cur.WriteString(string(rs[i : end+1]))
			i = end
		case c == '|' || c == ';' || c == '>' || c == '<' || c == '&':
			flush()
			return words
		default:
			inWord = true
			cur.WriteRune(c)
		}
	}
	flush()
	return words
}

// placeholderEnd returns the index of the > closing a <placeholder> word that
// starts at i, or -1 when the < is a redirection.
func placeholderEnd(rs []rune, i int) int {
	for j := i + 1; j < len(rs); j++ {
		switch rs[j] {
		case '>':
			if j > i+1 {
				return j
			}
			return -1
		case ' ', '\t', '<', '|', ';', '&':
			return -1
		}
	}
	return -1
}
