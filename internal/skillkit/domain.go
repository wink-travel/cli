package skillkit

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

const (
	coreSkillName   = "wink-cli"
	maxDomainLines  = 130
	dryRunFlag      = "--dry-run"
	useWhenPrefix   = "Use when"
	notForPrefix    = "Not for"
	domainNamePrefx = coreSkillName + "-"
)

var sentenceEnd = regexp.MustCompile(`[.!?]\s+`)

// ValidateDomainSkill returns one error per rule a domain skill (any bundled skill but wink-cli) breaks.
// The caller skips wink-cli itself.
func ValidateDomainSkill(s Skill) []error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if !strings.HasPrefix(s.Name, domainNamePrefx) {
		add("name must start with %q, got %q", domainNamePrefx, s.Name)
	}
	sentences := sentencesOf(s.Description)
	if len(sentences) == 0 || !strings.HasPrefix(sentences[0], useWhenPrefix) {
		add("description must start with %q", useWhenPrefix)
	}
	if !hasPrefixed(sentences, notForPrefix) {
		add("description must contain a sentence starting with %q", notForPrefix)
	}

	md, ok := skillMarkdown(s)
	if !ok {
		add("SKILL.md is missing")
		return errs
	}
	body := md
	if i := bytes.Index(md, frontmatterEnd); i >= 0 && bytes.HasPrefix(md, frontmatterStart) {
		body = md[i+len(frontmatterEnd):]
	}
	if !bytes.Contains(body, []byte(coreSkillName)) {
		add("SKILL.md body must mention %s", coreSkillName)
	}
	if !bytes.Contains(body, []byte(dryRunFlag)) {
		add("SKILL.md body must mention %s", dryRunFlag)
	}
	if n := bytes.Count(md, []byte("\n")); n > maxDomainLines {
		add("SKILL.md must be at most %d lines, got %d", maxDomainLines, n)
	}
	return errs
}

func skillMarkdown(s Skill) ([]byte, bool) {
	for _, f := range s.Files {
		if f.Path == skillFile {
			return f.Data, true
		}
	}
	return nil, false
}

// sentencesOf splits text into trimmed sentences at ". ", "! " and "? " boundaries.
func sentencesOf(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for text != "" {
		loc := sentenceEnd.FindStringIndex(text)
		if loc == nil {
			out = append(out, text)
			break
		}
		out = append(out, text[:loc[0]+1])
		text = text[loc[1]:]
	}
	return out
}

func hasPrefixed(sentences []string, prefix string) bool {
	for _, s := range sentences {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}
