package skillkit

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wink-travel/cli/skills"
)

const (
	evalsDir    = "../../skills/evals"
	minPositive = 5
	minNearMiss = 2
	minNegative = 1
)

type nearMiss struct {
	Prompt string `json:"prompt"`
	Expect string `json:"expect"`
}

type evalFixture struct {
	Skill    string     `json:"skill"`
	Positive []string   `json:"positive"`
	NearMiss []nearMiss `json:"nearMiss"`
	Negative []string   `json:"negative"`
}

func loadBundled(t *testing.T) []Skill {
	t.Helper()
	bundled, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("bundled skills: %v", err)
	}
	return bundled
}

func loadFixtures(t *testing.T, bundled []Skill) map[string]evalFixture {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(evalsDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, s := range bundled {
		known[s.Name] = true
	}
	out := map[string]evalFixture{}
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Clean(p))
		if err != nil {
			t.Fatal(err)
		}
		var f evalFixture
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&f); err != nil {
			t.Fatalf("%s: invalid JSON: %v", p, err)
		}
		if !known[f.Skill] {
			t.Errorf("%s: fixture names skill %q, which is not bundled", p, f.Skill)
			continue
		}
		if filepath.Base(p) != f.Skill+".json" {
			t.Errorf("%s: file name must be %s.json", p, f.Skill)
		}
		out[f.Skill] = f
	}
	for _, s := range bundled {
		if _, ok := out[s.Name]; !ok {
			t.Errorf("bundled skill %s has no fixture file %s/%s.json", s.Name, evalsDir, s.Name)
		}
	}
	return out
}

func describeScores(rs []Result) string {
	var b strings.Builder
	for i, r := range rs {
		if i == 3 {
			break
		}
		b.WriteString(r.Skill + "=" + formatScore(r.Score) + " ")
	}
	return b.String()
}

func formatScore(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func TestTriggerEvals(t *testing.T) {
	bundled := loadBundled(t)
	fixtures := loadFixtures(t, bundled)
	for _, s := range bundled {
		f, ok := fixtures[s.Name]
		if !ok {
			continue
		}
		t.Run(s.Name, func(t *testing.T) {
			if len(f.Positive) < minPositive {
				t.Errorf("needs >= %d positive prompts, has %d", minPositive, len(f.Positive))
			}
			if len(f.NearMiss) < minNearMiss {
				t.Errorf("needs >= %d near-miss prompts, has %d", minNearMiss, len(f.NearMiss))
			}
			if len(f.Negative) < minNegative {
				t.Errorf("needs >= %d negative prompts, has %d", minNegative, len(f.Negative))
			}
			for _, p := range f.Positive {
				rs := Score(p, bundled)
				if got, ok := Winner(rs, TriggerMargin); !ok || got != f.Skill {
					t.Errorf("positive %q: want %s, got %q (ok=%v) [%s]", p, f.Skill, got, ok, describeScores(rs))
				}
			}
			for _, n := range f.NearMiss {
				if n.Expect == f.Skill {
					t.Errorf("near miss %q expects the fixture's own skill: move it to positive", n.Prompt)
				}
				rs := Score(n.Prompt, bundled)
				if got, ok := Winner(rs, TriggerMargin); !ok || got != n.Expect {
					t.Errorf("near miss %q: want %s, got %q (ok=%v) [%s]", n.Prompt, n.Expect, got, ok, describeScores(rs))
				}
			}
			// Negatives belong to no Wink skill, so no skill may win them clearly. The one exception: a negative in
			// wink-cli's own file may be won by wink-cli, because generic CLI prompts are legitimately the core skill's.
			for _, p := range f.Negative {
				rs := Score(p, bundled)
				got, ok := Winner(rs, TriggerMargin)
				if ok && (got != coreSkillName || f.Skill != coreSkillName) {
					t.Errorf("negative %q: %s must not win clearly [%s]", p, got, describeScores(rs))
				}
			}
		})
	}
}

func TestTriggerFixturesAreNotEmbedded(t *testing.T) {
	err := fs.WalkDir(skills.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(p, "evals") {
			t.Errorf("fixture path %q is embedded in the binary", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var quotedPhrase = regexp.MustCompile(`"([^"]+)"`)

// maxPhraseOverlap is the share of a quoted phrase's terms a prompt may reuse before it counts as a copy.
const maxPhraseOverlap = 0.7

func sharedShare(prompt, phrase string) float64 {
	phraseTerms := newSet(terms(phrase))
	if len(phraseTerms) == 0 {
		return 0
	}
	promptTerms := newSet(terms(prompt))
	shared := 0
	for w := range phraseTerms {
		if promptTerms[w] {
			shared++
		}
	}
	return float64(shared) / float64(len(phraseTerms))
}

func TestTriggerFixturePromptsDoNotQuoteDescriptions(t *testing.T) {
	bundled := loadBundled(t)
	var phrases []string
	for _, s := range bundled {
		for _, m := range quotedPhrase.FindAllStringSubmatch(s.Description, -1) {
			phrases = append(phrases, m[1])
		}
	}
	if len(phrases) == 0 {
		t.Fatal("no quoted example phrases found in the bundled descriptions: the guard would check nothing")
	}
	for name, f := range loadFixtures(t, bundled) {
		prompts := append([]string{}, f.Positive...)
		prompts = append(prompts, f.Negative...)
		for _, n := range f.NearMiss {
			prompts = append(prompts, n.Prompt)
		}
		for _, p := range prompts {
			for _, ph := range phrases {
				if share := sharedShare(p, ph); share > maxPhraseOverlap {
					t.Errorf("%s: prompt %q reuses %.0f%% of the description phrase %q", name, p, share*100, ph)
				}
			}
		}
	}
}

func TestTriggerSharedShare(t *testing.T) {
	if got := sharedShare("cancel the booking", "cancel this booking"); got != 1 {
		t.Fatalf("copy should share everything, got %v", got)
	}
	if got := sharedShare("send a test booking", "make a test booking"); got > maxPhraseOverlap {
		t.Fatalf("a reworded prompt must pass, got %v", got)
	}
}
