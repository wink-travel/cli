package skillkit

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

const (
	coreSkillName    = "wink-cli"
	maxDomainLines   = 130
	dryRunFlag       = "--dry-run"
	useWhenPrefix    = "Use when"
	notForPrefix     = "Not for"
	domainNamePrefix = coreSkillName + "-"
)

var sentenceEnd = regexp.MustCompile(`[.!?]\s+`)

// ValidateDomainSkill returns one error per rule a domain skill (any bundled skill but wink-cli) breaks.
// The caller skips wink-cli itself.
func ValidateDomainSkill(s Skill) []error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if !strings.HasPrefix(s.Name, domainNamePrefix) {
		add("name must start with %q, got %q", domainNamePrefix, s.Name)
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
	if !bytes.Contains(introParagraph(body), []byte("`"+coreSkillName+"`")) {
		add("SKILL.md first paragraph after the heading must mention `%s`", coreSkillName)
	}
	if !bytes.Contains(body, []byte(dryRunFlag)) {
		add("SKILL.md body must mention %s", dryRunFlag)
	}
	if n := bytes.Count(md, []byte("\n")); n > maxDomainLines {
		add("SKILL.md must be at most %d lines, got %d", maxDomainLines, n)
	}
	return errs
}

// introParagraph returns the first paragraph after the H1 heading (the precondition line), or of the
// body when it has none.
// Headings inside fenced code are not headings.
func introParagraph(body []byte) []byte {
	var para []string
	inFence := false
	for _, line := range strings.Split(string(body), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
		}
		switch {
		case !inFence && strings.HasPrefix(line, "# "):
			para = nil
		case trimmed == "" && len(para) > 0:
			return []byte(strings.Join(para, "\n"))
		case trimmed != "":
			para = append(para, line)
		}
	}
	return []byte(strings.Join(para, "\n"))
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
