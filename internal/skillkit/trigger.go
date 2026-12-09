package skillkit

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

const (
	// TriggerMargin is how far the best skill must lead the runner-up for the prompt to count as routed.
	TriggerMargin = 1.0

	// MinTriggerScore is the least score the best skill needs to count as routed: one quoted word (2.0) is
	// not enough, so an unrelated prompt that shares a single common word with a description abstains.
	MinTriggerScore = 3.0

	looseTermWeight  = 1.0 // a word of the "Use when" half or its "Covers" list
	quotedTermWeight = 2.0 // a word of a quoted example phrase
	negativeWeight   = 1.0 // a word of the "Not for" half
	minStemLength    = 4
)

// Result is one skill's score for a prompt.
type Result struct {
	Skill string
	Score float64
}

var (
	wordPattern   = regexp.MustCompile("[a-z0-9]+")
	quotedPattern = regexp.MustCompile(`"([^"]+)"`)
	// stopWords also holds "wink", "cli" and "platform": they appear in every description, so they carry no
	// signal, and the core skill's "any mention of wink" trigger has no weight in this scorer.
	stopWords = newSet(strings.Fields(`a an and any are as at be but by can do for from get has have how i if in into is it
		its me my of on or our so that the their them then there these this to up us was we what when where which who
		will with you your user wants want need needs use not also such other like just should would could please
		wink cli platform`))
)

func newSet(words []string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// Score rates how well each skill's description matches the prompt: the weight of the prompt words found in the
// "Use when" half minus the weight of those found in the "Not for" half. The result holds every skill, best first,
// ties by name.
func Score(prompt string, skills []Skill) []Result {
	words := newSet(terms(prompt))
	out := make([]Result, 0, len(skills))
	for _, s := range skills {
		positive, negative := descriptionTerms(s.Description)
		out = append(out, Result{Skill: s.Name, Score: overlap(words, positive) - overlap(words, negative)})
	}
	slices.SortFunc(out, func(a, b Result) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), strings.Compare(a.Skill, b.Skill))
	})
	return out
}

// Winner names the top skill when its score reaches MinTriggerScore and it leads the runner-up by at least margin.
// A tie, an empty list or a score below the floor has no winner.
func Winner(rs []Result, margin float64) (string, bool) {
	if len(rs) == 0 || rs[0].Score < MinTriggerScore {
		return "", false
	}
	second := 0.0
	if len(rs) > 1 {
		second = max(0, rs[1].Score)
	}
	if rs[0].Score-second < margin {
		return "", false
	}
	return rs[0].Skill, true
}

func overlap(words map[string]bool, weighted map[string]float64) float64 {
	var sum float64
	for t, w := range weighted {
		if words[t] {
			sum += w
		}
	}
	return sum
}

// descriptionTerms splits a description at its "Not for" sentence: everything before it yields positive terms
// (quoted phrases weigh more), the "Not for" sentence yields negative terms.
func descriptionTerms(description string) (positive, negative map[string]float64) {
	positive, negative = map[string]float64{}, map[string]float64{}
	inNegative := false
	for _, sentence := range sentencesOf(description) {
		if strings.HasPrefix(sentence, notForPrefix) {
			inNegative = true
		} else if inNegative {
			continue // later sentences clarify the scope; they are neither triggers nor exclusions
		}
		if inNegative {
			addTerms(negative, sentence, negativeWeight)
			continue
		}
		loose := quotedPattern.ReplaceAllString(sentence, " ")
		addTerms(positive, loose, looseTermWeight)
		for _, m := range quotedPattern.FindAllStringSubmatch(sentence, -1) {
			addTerms(positive, m[1], quotedTermWeight)
		}
	}
	// A word the skill also triggers on cannot count against it: "master rate" is in scope for the rates skill
	// even though its "Not for" half names a master rate in another skill's hands.
	for t := range negative {
		if _, ok := positive[t]; ok {
			delete(negative, t)
		}
	}
	return positive, negative
}

func addTerms(into map[string]float64, text string, weight float64) {
	for _, t := range terms(text) {
		into[t] = max(into[t], weight)
	}
}

// terms lowercases text, splits it into words, drops stop words and folds plurals.
func terms(text string) []string {
	var out []string
	for _, w := range wordPattern.FindAllString(strings.ToLower(text), -1) {
		if stopWords[w] {
			continue
		}
		out = append(out, stem(w))
	}
	return out
}

// stem folds a plural to its singular: "bookings" and "booking", "policies" and "policy", "branches" and "branch".
func stem(w string) string {
	if len(w) < minStemLength {
		return w
	}
	switch {
	case strings.HasSuffix(w, "ies"):
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "sses"), strings.HasSuffix(w, "xes"), strings.HasSuffix(w, "ches"), strings.HasSuffix(w, "shes"):
		return w[:len(w)-2]
	case strings.HasSuffix(w, "ss"), strings.HasSuffix(w, "us"), strings.HasSuffix(w, "is"):
		return w
	case strings.HasSuffix(w, "s"):
		return w[:len(w)-1]
	}
	return w
}
