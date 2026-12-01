// Package generate writes the table of operations that the platform commands are built from.
package generate

import (
	"regexp"
	"slices"
	"strings"
)

var (
	camelHump = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	notAWord  = regexp.MustCompile(`[^A-Za-z0-9]+`)
	numbered  = regexp.MustCompile(`_[0-9]+$`)
	idSuffix  = regexp.MustCompile(`-(identifier|id)$`)
)

// kebab is s in lower case, its words joined by "-".
func kebab(s string) string {
	s = notAWord.ReplaceAllString(camelHump.ReplaceAllString(s, "${1}-${2}"), "-")
	return strings.Trim(strings.ToLower(s), "-")
}

func endsWith(word string, endings ...string) bool {
	return slices.ContainsFunc(endings, func(e string) bool { return strings.HasSuffix(word, e) })
}

// singular is the singular of an English word, as far as the specs need it.
func singular(word string) string {
	switch {
	case endsWith(word, "analytics", "settings", "status"):
		return word
	case endsWith(word, "ies"):
		return strings.TrimSuffix(word, "ies") + "y"
	case endsWith(word, "ss", "us", "is"):
		return word
	case endsWith(word, "xes", "ches", "shes", "sses"):
		return strings.TrimSuffix(word, "es")
	}
	return strings.TrimSuffix(word, "s")
}

// resourceName is the tag as a word of a command, without leading words that repeat the group.
func resourceName(group, tag string) string {
	words, repeated := strings.Split(kebab(tag), "-"), strings.Split(group, "-")
	if len(words) > len(repeated) && slices.Equal(words[:len(repeated)], repeated) {
		words = words[len(repeated):]
	}
	words[len(words)-1] = singular(words[len(words)-1])
	return strings.Join(words, "-")
}

// verbName is the operationId without what the group and the resource already say.
func verbName(group, resource, operationID string) string {
	id := kebab(numbered.ReplaceAllString(operationID, ""))
	suffix := regexp.MustCompile("-as-" + regexp.QuoteMeta(group) + `\b`)
	words, plural := withoutResource(strings.Split(suffix.ReplaceAllString(id, ""), "-"), strings.Split(resource, "-"))
	if words[0] == "load" {
		words[0] = "show"
	}
	if words[0] == "show" && plural {
		words[0] = "list"
	}
	return strings.Join(words, "-")
}

// withoutResource takes the resource, or an ending of it, out from directly after the first word. A
// resource of two or more words is also taken out further on. plural says that what was taken out was
// in the plural. Words are taken from nowhere else.
func withoutResource(words, resource []string) (left []string, plural bool) {
	for k := range resource {
		if rest, plural, found := cut(words, resource[k:], 1); found {
			return rest, plural
		}
	}
	for i := 2; len(resource) > 1 && i < len(words); i++ {
		if rest, plural, found := cut(words, resource, i); found {
			return rest, plural
		}
	}
	return words, false
}

// cut takes part out of words at position i, singular or plural.
func cut(words, part []string, i int) (rest []string, plural, found bool) {
	end := i + len(part)
	same := func(a, b string) bool { return singular(a) == singular(b) }
	if end > len(words) || !slices.EqualFunc(words[i:end], part, same) {
		return words, false, false
	}
	return slices.Concat(words[:i], words[end:]), words[end-1] != part[len(part)-1], true
}

// shownResource is the resource as the command has it: without the words that the group has just
// said, singular or plural. It is empty when nothing is left, as for the webhooks of "webhooks".
func shownResource(group, resource string) string {
	said, words := strings.Split(group, "-"), strings.Split(resource, "-")
	same := func(a, b string) bool { return singular(a) == singular(b) }
	if len(words) < len(said) || !slices.EqualFunc(words[:len(said)], said, same) {
		return resource
	}
	return strings.Join(words[len(said):], "-")
}

// commandName is the resource and verb of an operation. The verb is worked out from the whole
// resource, and the resource shown may be shorter.
func commandName(group, tag, operationID string) (resource, verb string) {
	resource = resourceName(group, tag)
	return shownResource(group, resource), verbName(group, resource, operationID)
}

// flagLabel is what a path parameter is called as a flag or an argument.
func flagLabel(parameter string) string {
	return idSuffix.ReplaceAllString(kebab(parameter), "")
}
