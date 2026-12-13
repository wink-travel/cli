package catalog

import (
	"reflect"
	"slices"
	"testing"
)

var sample = []Entry{
	{Command: "extranet booking list", Group: "extranet", Description: "Lists the bookings of the property"},
	{Command: "extranet booking cancel", Group: "extranet", Description: "Cancels a booking"},
	{Command: "extranet room cancel-hold", Group: "extranet", Description: "Releases the hold on a room"},
	{Command: "auth login", Group: "auth", Description: "Log in to the platform"},
}

func commands(entries []Entry) []string {
	var names []string
	for _, e := range entries {
		names = append(names, e.Command)
	}
	return names
}

func TestSearchRanksTheCommandThatMatchesEveryWordFirst(t *testing.T) {
	got := commands(Search(sample, "cancel a booking"))
	if len(got) < 1 || got[0] != "extranet booking cancel" {
		t.Fatalf("got %v", got)
	}
	if !slices.Contains(got, "extranet room cancel-hold") || !slices.Contains(got, "extranet booking list") {
		t.Errorf("a partial match is still listed after it: %v", got)
	}
	if slices.Contains(got, "auth login") {
		t.Errorf("auth login matches nothing: %v", got)
	}
}

func TestSearchFindsPluralsAndDescriptions(t *testing.T) {
	if got := commands(Search(sample, "bookings")); len(got) != 2 {
		t.Errorf("plural: %v", got)
	}
	if got := commands(Search(sample, "release")); len(got) != 1 || got[0] != "extranet room cancel-hold" {
		t.Errorf("description: %v", got)
	}
}

func TestShortWordsOnlyMatchWholeWords(t *testing.T) {
	entries := []Entry{
		{Command: "user show", Description: "Shows the identifier and the id of a user"},
		{Command: "user list", Description: "Lists the users that provide a valid email"},
	}
	if got := commands(Search(entries, "id")); len(got) != 1 || got[0] != "user show" {
		t.Errorf("got %v", got)
	}
}

func TestBestMatchNeedsEveryWord(t *testing.T) {
	if e, ok := BestMatch(sample, "cancel booking"); !ok || e.Command != "extranet booking cancel" {
		t.Errorf("got %v %v", e, ok)
	}
	if e, ok := BestMatch(sample, "cancel flights"); ok {
		t.Errorf("a partial match is no suggestion: %v", e)
	}
	if _, ok := BestMatch(sample, "the"); ok {
		t.Error("filler words match nothing")
	}
}

func TestSearchOfOnlyFillerWordsFindsNothing(t *testing.T) {
	if got := Search(sample, "a the of"); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestSearchLeavesTheEntriesAlone(t *testing.T) {
	before := slices.Clone(sample)
	Search(sample, "cancel")
	if !reflect.DeepEqual(before, sample) {
		t.Error("changed")
	}
}

func TestGroupsAndInGroup(t *testing.T) {
	if got := Groups(sample); !slices.Equal(got, []string{"auth", "extranet"}) {
		t.Errorf("groups %v", got)
	}
	if got := InGroup(sample, "auth"); len(got) != 1 || len(sample) != 4 {
		t.Errorf("in group %v", got)
	}
}
