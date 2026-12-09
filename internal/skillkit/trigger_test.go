package skillkit

import "testing"

func triggerSkills() []Skill {
	return []Skill{
		{Name: "wink-cli-reservations", Description: "Use when the user wants to handle guest bookings and reviews, for example \"cancel this booking\" or \"reply to a guest review\". Covers refunds. Not for prices or rate plans (wink-cli-rates)."},
		{Name: "wink-cli-rates", Description: "Use when the user wants to change prices and availability, for example \"close these dates\" or \"add a rate plan\". Covers the daily rate grid. Not for bookings or reviews (wink-cli-reservations)."},
		{Name: "wink-cli", Description: "Use when you need to call the Wink Platform from a shell. Covers signing in and choosing the account."},
	}
}

func winnerOf(t *testing.T, prompt string) (string, bool) {
	t.Helper()
	rs := Score(prompt, triggerSkills())
	if len(rs) != len(triggerSkills()) {
		t.Fatalf("want all skills scored, got %d", len(rs))
	}
	return Winner(rs, TriggerMargin)
}

func TestTriggerMatchingDescriptionWins(t *testing.T) {
	got, ok := winnerOf(t, "I need to refund a guest for a booking")
	if !ok || got != "wink-cli-reservations" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
}

func TestTriggerNotForDemotes(t *testing.T) {
	rs := Score("change the rate plan prices for bookings", triggerSkills())
	if rs[0].Skill != "wink-cli-rates" {
		t.Fatalf("want rates first, got %v", rs)
	}
	var res float64
	for _, r := range rs {
		if r.Skill == "wink-cli-reservations" {
			res = r.Score
		}
	}
	plain := Score("bookings", triggerSkills())
	var resPlain float64
	for _, r := range plain {
		if r.Skill == "wink-cli-reservations" {
			resPlain = r.Score
		}
	}
	if res >= resPlain {
		t.Fatalf("negative terms (prices, rate plan) should lower reservations: %v >= %v", res, resPlain)
	}
}

func TestTriggerNotForSparesWordsTheSkillAlsoTriggersOn(t *testing.T) {
	skills := []Skill{{Name: "wink-cli-a", Description: "Use when the user wants a \"master rate\" priced. Not for the master plan (wink-cli-b)."}}
	rs := Score("master rate", skills)
	if rs[0].Score != 4 {
		t.Fatalf("master is a trigger word of the skill, so its Not-for mention must not subtract: got %v", rs[0].Score)
	}
}

func TestTriggerNoOverlapHasNoWinner(t *testing.T) {
	if got, ok := winnerOf(t, "bake a sourdough loaf"); ok {
		t.Fatalf("unexpected winner %q", got)
	}
	if _, ok := winnerOf(t, ""); ok {
		t.Fatal("empty prompt must not win")
	}
}

func TestTriggerTieIsAmbiguous(t *testing.T) {
	skills := []Skill{
		{Name: "wink-cli-a", Description: "Use when the user wants widgets."},
		{Name: "wink-cli-b", Description: "Use when the user wants widgets."},
	}
	rs := Score("widgets", skills)
	if rs[0].Score != rs[1].Score || rs[0].Score <= 0 {
		t.Fatalf("expected a positive tie, got %v", rs)
	}
	if got, ok := Winner(rs, TriggerMargin); ok {
		t.Fatalf("tie must be ambiguous, got %q", got)
	}
	if rs[0].Skill != "wink-cli-a" {
		t.Fatalf("ties sort by name, got %v", rs)
	}
}

func TestTriggerCaseAndPunctuationDoNotMatter(t *testing.T) {
	a := Score("Cancel this booking.", triggerSkills())
	b := Score("cancel this booking", triggerSkills())
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("differ at %d: %v vs %v", i, a[i], b[i])
		}
	}
}

func TestTriggerPluralsFold(t *testing.T) {
	a := Score("bookings", triggerSkills())
	b := Score("booking", triggerSkills())
	if a[0] != b[0] || a[0].Score <= 0 {
		t.Fatalf("plural should match singular: %v vs %v", a[0], b[0])
	}
}

func TestTriggerWithoutNotForHasNoNegativeTerms(t *testing.T) {
	got, ok := winnerOf(t, "signing in and choosing the account")
	if !ok || got != "wink-cli" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	for _, r := range Score("signing in and choosing the account", triggerSkills()) {
		if r.Skill == "wink-cli" && r.Score <= 0 {
			t.Fatalf("core skill score must be positive: %v", r)
		}
	}
}

func TestTriggerWinnerEdgeCases(t *testing.T) {
	if _, ok := Winner(nil, TriggerMargin); ok {
		t.Fatal("no results, no winner")
	}
	if got, ok := Winner([]Result{{Skill: "x", Score: MinTriggerScore}}, TriggerMargin); !ok || got != "x" {
		t.Fatalf("single positive result wins, got %q %v", got, ok)
	}
	if _, ok := Winner([]Result{{Skill: "x", Score: -1}, {Skill: "y", Score: -2}}, TriggerMargin); ok {
		t.Fatal("non-positive top score has no winner")
	}
}

func TestTriggerWinnerLeadEqualToMarginIsOK(t *testing.T) {
	got, ok := Winner([]Result{{Skill: "x", Score: 4}, {Skill: "y", Score: 3}}, 1)
	if !ok || got != "x" {
		t.Fatalf("a lead equal to the margin wins, got %q %v", got, ok)
	}
	if _, ok := Winner([]Result{{Skill: "x", Score: 4.5}, {Skill: "y", Score: 4}}, 1); ok {
		t.Fatal("a lead below the margin has no winner")
	}
}

func TestTriggerWinnerFloorsNegativeRunnerUp(t *testing.T) {
	if _, ok := Winner([]Result{{Skill: "x", Score: 4}, {Skill: "y", Score: -5}}, 5); ok {
		t.Fatal("a negative runner-up must not inflate the lead past the margin")
	}
}

func TestTriggerQuotedWordOutweighsLooseWord(t *testing.T) {
	skills := []Skill{{Name: "a", Description: "Use when apples matter, for example \"banana\"."}}
	quoted := Score("banana", skills)[0].Score
	loose := Score("apples", skills)[0].Score
	if quoted <= loose || loose <= 0 {
		t.Fatalf("quoted %v should outweigh loose %v", quoted, loose)
	}
}

func TestTriggerSentenceAfterNotForIsIgnored(t *testing.T) {
	skills := []Skill{{Name: "a", Description: "Use when apples matter. Not for pears. Creating cherries is not covered."}}
	if got := Score("cherries", skills)[0].Score; got != 0 {
		t.Fatalf("sentence after Not for must be ignored, got %v", got)
	}
	if got := Score("pears", skills)[0].Score; got >= 0 {
		t.Fatalf("Not for sentence must penalise, got %v", got)
	}
}

func TestTriggerStem(t *testing.T) {
	for in, want := range map[string]string{
		"bookings": "booking", "policies": "policy", "branches": "branch", "dishes": "dish",
		"boxes": "box", "classes": "class", "class": "class", "status": "status", "analysis": "analysis",
		"bus": "bus", "rates": "rate", "booking": "booking",
	} {
		if got := stem(in); got != want {
			t.Errorf("stem(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTriggerWinnerNeedsMinimumScore(t *testing.T) {
	if _, ok := Winner([]Result{{Skill: "x", Score: MinTriggerScore - 0.5}}, TriggerMargin); ok {
		t.Fatal("a top score below the floor has no winner")
	}
	if got, ok := Winner([]Result{{Skill: "x", Score: MinTriggerScore}, {Skill: "y", Score: 0}}, TriggerMargin); !ok || got != "x" {
		t.Fatalf("a top score at the floor wins, got %q %v", got, ok)
	}
}

func TestTriggerSingleQuotedWordAbstains(t *testing.T) {
	skills := []Skill{{Name: "a", Description: "Use when the user wants to handle guests, for example \"cancel this booking\"."}}
	if got, ok := Winner(Score("please cancel my subscription", skills), TriggerMargin); ok {
		t.Fatalf("one shared quoted word must abstain, got %q", got)
	}
}
