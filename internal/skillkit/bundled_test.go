package skillkit

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wink-travel/cli/skills"
)

func TestBundledReadsTheEmbeddedSkills(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	i := slices.IndexFunc(got, func(k Skill) bool { return k.Name == "wink-cli" })
	if i < 0 {
		t.Fatalf("want wink-cli among the skills, got %+v", got)
	}
	s := got[i]
	if s.Version == "" || s.Description == "" {
		t.Errorf("version/description empty: %+v", s)
	}
	var paths []string
	for _, f := range s.Files {
		paths = append(paths, f.Path)
	}
	if !slices.Contains(paths, "SKILL.md") {
		t.Errorf("SKILL.md missing from %v", paths)
	}
	if !slices.IsSorted(paths) {
		t.Errorf("files not sorted: %v", paths)
	}
}

func TestBundledSetIsExactlyTheNineSkills(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var names []string
	for _, k := range got {
		names = append(names, k.Name)
	}
	slices.Sort(names)
	want := []string{"wink-cli", "wink-cli-analytics", "wink-cli-distribution", "wink-cli-property", "wink-cli-publish", "wink-cli-rates", "wink-cli-reservations", "wink-cli-settings", "wink-cli-studio"}
	if !slices.Equal(names, want) {
		t.Errorf("bundled skills = %v, want %v", names, want)
	}
}

func TestCoreSkillRoutesToEveryDomainSkill(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var core string
	for _, k := range got {
		if k.Name == "wink-cli" {
			for _, f := range k.Files {
				if f.Path == "SKILL.md" {
					core = string(f.Data)
				}
			}
		}
	}
	for _, k := range got {
		if k.Name != "wink-cli" && !strings.Contains(core, k.Name) {
			t.Errorf("wink-cli SKILL.md does not name %s", k.Name)
		}
	}
}

func TestBundledRejectsAnInvalidSkill(t *testing.T) {
	fsys := fstest.MapFS{
		"Bad_Skill/SKILL.md": {Data: []byte("---\nname: Bad_Skill\ndescription: x\n---\nbody\n")},
	}
	_, err := Bundled(fsys)
	if err == nil || !strings.Contains(err.Error(), "Bad_Skill") {
		t.Fatalf("want error naming Bad_Skill, got %v", err)
	}
}

func TestHashesAreStable(t *testing.T) {
	s := Skill{Name: "x", Files: []File{{Path: "SKILL.md", Data: []byte("abc")}}}
	h := s.Hashes()
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if len(h) != 1 || h["SKILL.md"] != want {
		t.Fatalf("got %v", h)
	}
}

// coreSkill returns the bundled wink-cli skill.
func coreSkill(t *testing.T) Skill {
	t.Helper()
	return skillNamed(t, "wink-cli")
}

// skillNamed returns a bundled skill.
func skillNamed(t *testing.T, name string) Skill {
	t.Helper()
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	i := slices.IndexFunc(got, func(k Skill) bool { return k.Name == name })
	if i < 0 {
		t.Fatalf("%s is not bundled", name)
	}
	return got[i]
}

func fileOf(s Skill, path string) ([]byte, bool) {
	i := slices.IndexFunc(s.Files, func(f File) bool { return f.Path == path })
	if i < 0 {
		return nil, false
	}
	return s.Files[i].Data, true
}

func TestCoreSkillBundlesTheMigrationReference(t *testing.T) {
	core := coreSkill(t)
	if _, ok := fileOf(core, "references/mcp-migration.md"); !ok {
		t.Fatal("references/mcp-migration.md is not bundled; run make generate")
	}
	md, _ := fileOf(core, "SKILL.md")
	for _, want := range []string{"](references/mcp-migration.md)", "--mcp-tool"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("wink-cli SKILL.md does not contain %q", want)
		}
	}
}

func TestMigrationReferenceMatchesTheDocument(t *testing.T) {
	ref, ok := fileOf(coreSkill(t), "references/mcp-migration.md")
	if !ok {
		t.Fatal("references/mcp-migration.md is not bundled; run make generate")
	}
	doc, err := os.ReadFile("../../docs/mcp-migration.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(ref) != string(doc) {
		t.Error("the skill's mcp-migration.md differs from docs/mcp-migration.md: run make generate")
	}
}

// A request about notifications must find its commands in the settings skill, with every removal previewed.
func TestSettingsSkillCoversNotifications(t *testing.T) {
	settings := skillNamed(t, "wink-cli-settings")
	md, ok := fileOf(settings, "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	text := string(md)
	for _, want := range []string{
		"wink settings notification list", "wink user notification list-all-notifications", "notification remove",
		`.group == "user"`, // the destructive commands the skill lists include the user group
	} {
		if !strings.Contains(text, want) {
			t.Errorf("wink-cli-settings SKILL.md does not contain %q", want)
		}
	}
	var settingsPreview, userPreview, caveat bool
	for _, line := range strings.Split(text, "\n") {
		settingsPreview = settingsPreview || strings.Contains(line, "settings notification remove") && strings.Contains(line, "--dry-run")
		userPreview = userPreview || strings.Contains(line, "user notification") && strings.Contains(line, "--dry-run")
		caveat = caveat || strings.Contains(line, "markedAsRemoved") && strings.Contains(line, "not documented")
		if strings.Contains(line, "user notification") && strings.Contains(line, "--account") &&
			!strings.Contains(line, "takes no account") && !strings.Contains(line, "is refused") {
			t.Errorf("a line suggests --account for user notification: %q", line)
		}
	}
	if !settingsPreview || !userPreview {
		t.Errorf("both removals need a --dry-run preview in SKILL.md: settings %v, user %v", settingsPreview, userPreview)
	}
	if !caveat {
		t.Error("SKILL.md does not say that the meaning of markedAsRemoved is not documented")
	}
	if n := strings.Count(text, "\n"); n > 130 {
		t.Errorf("SKILL.md has %d lines, want at most 130", n)
	}
	if !strings.Contains(text, "and the notifications of the signed-in user") {
		t.Error("the introduction does not say that the skill covers the signed-in user's notifications")
	}
	description := settings.Description
	if n := strings.Count(description, `" or "`); n > 1 {
		t.Errorf("the description chains quoted phrases with %d bare \"or\": use commas and one \"or\"", n)
	}
	examples, ok := fileOf(settings, "references/worked-examples.md")
	if !ok {
		t.Fatal("worked-examples.md is not bundled")
	}
	if strings.Contains(string(examples), "All commands need an account in force") {
		t.Error("worked-examples.md says every command needs an account, but user notification takes none")
	}
	for _, want := range []string{"## 4.", "wink user notification remove <message> --dry-run", "wink user notification list-all-notifications --jq '.[] | {id, name, createdDate, markedAsRemoved}'"} {
		if !strings.Contains(string(examples), want) {
			t.Errorf("worked-examples.md does not contain %q", want)
		}
	}
}

// An agent that finds wink missing is offered Homebrew first, where brew exists, and is still asked to ask before installing.
// Each install bullet names its own command, so that the order of the lines in the block cannot mislead.
func TestCoreSkillOffersHomebrewFirst(t *testing.T) {
	md, ok := fileOf(coreSkill(t), "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	var bullets []string
	var block []string
	intro, inList, inBlock := false, false, false
	for _, line := range strings.Split(string(md), "\n") {
		switch {
		case strings.Contains(line, "If the command is missing"):
			intro, inList = strings.Contains(line, "do not install without asking"), true
		case inBlock && strings.HasPrefix(line, "```"):
			inBlock, inList = false, false
		case inList && strings.HasPrefix(line, "```text"):
			inBlock = true
		case inBlock:
			block = append(block, line)
		case inList && strings.HasPrefix(line, "- "):
			bullets = append(bullets, line)
		}
	}
	if !intro {
		t.Error("the install list does not say \"do not install without asking\"")
	}
	if len(bullets) < 4 {
		t.Fatalf("want at least four install bullets (Homebrew, download, Go, container), got %d", len(bullets))
	}
	brew := bullets[0]
	for _, want := range []string{"If `brew` is on the PATH", "`command -v brew`", "offer Homebrew", "`brew install wink-travel/tap/wink-cli`", "`brew update && brew upgrade wink-cli`"} {
		if !strings.Contains(brew, want) {
			t.Errorf("the first bullet does not contain %q: %q", want, brew)
		}
	}
	if strings.Contains(brew, "macOS and Linux") {
		t.Errorf("the Homebrew bullet names platforms that are not all verified (#28): %q", brew)
	}
	var goBullet string
	for _, b := range bullets[1:] {
		if strings.Contains(b, "With Go") {
			goBullet = b
		}
	}
	if !strings.Contains(goBullet, "`go install` line") || strings.Contains(goBullet, "the command below") {
		t.Errorf("the Go bullet must name its line, not say \"the command below\": %q", goBullet)
	}
	text := strings.Join(block, "\n")
	if brewAt, goAt := strings.Index(text, "brew install"), strings.Index(text, "go install"); brewAt < 0 || goAt < 0 || brewAt > goAt {
		t.Errorf("in the install block, Homebrew should come before go install: %q", text)
	}
	if strings.Contains(text, "upgrade") {
		t.Errorf("the install block holds an upgrade command: %q", text)
	}
}

func TestStudioSkillCarriesItsTraps(t *testing.T) {
	studio := skillNamed(t, "wink-cli-studio")
	md, ok := fileOf(studio, "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	for _, want := range []string{"itinerary", "adults", "90-day", "CURATED", "--dry-run", `.group == "studio"`, "introductoryMessage"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("SKILL.md lacks %q", want)
		}
	}
	ex, ok := fileOf(studio, "references/worked-examples.md")
	if !ok {
		t.Fatal("references/worked-examples.md is not bundled")
	}
	for _, want := range []string{"## 1.", "## 2.", "## 3."} {
		if !strings.Contains(string(ex), want) {
			t.Errorf("worked-examples.md lacks %q", want)
		}
	}
	notFor := ""
	for _, sentence := range strings.Split(studio.Description, ". ") {
		if strings.HasPrefix(sentence, "Not for") {
			notFor = sentence
		}
	}
	if !strings.Contains(notFor, "WinkLinks") {
		t.Errorf("the Not for sentence must mention WinkLinks, got %q", notFor)
	}
	if strings.Contains(studio.Description, "catalog") {
		t.Error("the description must not name catalog, the skill does not teach it")
	}
	text := string(md)
	at := strings.Index(text, "## Safety")
	if at < 0 {
		t.Fatal("SKILL.md has no ## Safety section")
	}
	safety := text[at:]
	for _, want := range []string{"copy-item-to-seller-inventory-list", "create-seller-inventory-list-with-supplier"} {
		if !strings.Contains(safety, want) {
			t.Errorf("the Safety list of commands that are not marked destructive must name %q", want)
		}
	}
	if strings.Contains(text, `"adults": "`) {
		t.Error("the search body example must not quote adults, the schema types it as an integer")
	}
	previewed, example := false, false
	for _, line := range strings.Split(safety, "\n") {
		if strings.Contains(line, "destructive") && strings.Contains(line, "--dry-run") {
			previewed = true
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "remove-request") && strings.Contains(line, "--dry-run") {
			example = true
		}
	}
	if !previewed {
		t.Error("the Safety section must say destructive commands are previewed with --dry-run")
	}
	if !example {
		t.Error("SKILL.md needs an example of remove-request with --dry-run")
	}
	if !strings.Contains(notFor, "wink-cli-publish") {
		t.Errorf("the Not for sentence must name wink-cli-publish, got %q", notFor)
	}
	if len(studio.Description) > 1024 {
		t.Errorf("the description is %d characters, the limit is 1024", len(studio.Description))
	}
	if strings.Contains(studio.Description, "no skill covers them yet") {
		t.Error("the description must not say no skill covers WinkLinks pages any more")
	}
}

func TestNeighboursPointToStudio(t *testing.T) {
	for _, name := range []string{"wink-cli-distribution", "wink-cli-analytics"} {
		t.Run(name, func(t *testing.T) {
			d := skillNamed(t, name).Description
			if n := len([]rune(d)); n > 1024 {
				t.Errorf("description is %d characters, the cap is 1024", n)
			}
			start := strings.Index(d, "Not for")
			if start < 0 {
				t.Fatal("no sentence starts with Not for")
			}
			if name == "wink-cli-distribution" && !strings.Contains(d, "promotions as such") && !strings.Contains(d, "promotions themselves") {
				t.Error("the description lost the line between switching a promotion per channel and the promotion itself")
			}
			sentence := d[start:]
			if end := strings.Index(sentence, ". "); end >= 0 {
				sentence = sentence[:end]
			}
			if !strings.Contains(sentence, "wink-cli-studio") {
				t.Errorf("the Not for sentence does not point to wink-cli-studio: %q", sentence)
			}
		})
	}
}

func TestPublishSkillCarriesItsTraps(t *testing.T) {
	publish := skillNamed(t, "wink-cli-publish")
	md, ok := fileOf(publish, "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	text := string(md)
	for _, want := range []string{
		"is-slug-unique", "--dry-run", "customizationIdentifier", `"link-manager"`, `"social"`, "mode", "No command connects a platform", "PUT",
		"remove-syndication-entry", "shortened-url remove", "remove-syndication-category", "remove-managed-social-settings-connection",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("SKILL.md lacks %q", want)
		}
	}
	at := strings.Index(text, "## Safety")
	if at < 0 {
		t.Fatal("SKILL.md has no ## Safety section")
	}
	found := false
	for _, line := range strings.Split(text[at:], "\n") {
		if strings.Contains(line, "destructive") && strings.Contains(line, "--dry-run") {
			found = true
		}
	}
	if !found {
		t.Error("the Safety section needs a line that names destructive and --dry-run together")
	}
	ex, ok := fileOf(publish, "references/worked-examples.md")
	if !ok {
		t.Fatal("references/worked-examples.md is not bundled")
	}
	for _, want := range []string{"## 1.", "## 2.", "## 3."} {
		if !strings.Contains(string(ex), want) {
			t.Errorf("worked-examples.md lacks %q", want)
		}
	}
	if strings.Contains(publish.Description, "affiliate") {
		t.Error("the description must not say affiliate, the commands act on any account")
	}
	job := func(from, to string) string {
		i, j := strings.Index(text, from), strings.Index(text, to)
		if i < 0 || j < i {
			t.Fatalf("SKILL.md lacks %q before %q", from, to)
		}
		return text[i:j]
	}
	job4 := job("## Job 4", "## Job 5")
	search, change := strings.Index(job4, "search-managed-social-posts"), strings.Index(job4, "update-managed-social-post-status")
	if search < 0 || change < 0 || search > change {
		t.Error("Job 4 must name search-managed-social-posts before update-managed-social-post-status")
	}
	if !strings.Contains(job4, "how many") || !strings.Contains(job4, "`status` is required") {
		t.Error("Job 4 must say how many posts will change and that `status` is required")
	}
	job2 := job("## Job 2", "## Job 3")
	slug := strings.Index(job2, "is-slug-unique")
	if slug < 0 || slug > strings.Index(job2, "update") || slug > strings.Index(job2, "consume-external-url") {
		t.Error("Job 2 must name is-slug-unique before update and consume-external-url")
	}
	intro := job("# wink-cli-publish", "## Job 1")
	if !strings.Contains(intro, "is-slug-unique") {
		t.Error("the first paragraph must name is-slug-unique as the command that is not account-scoped")
	}
	if !strings.Contains(job2, "no account") || !strings.Contains(job2, "--account") {
		t.Error("Job 2 must say is-slug-unique takes no account and that --account must not be passed")
	}
	if !strings.Contains(job4, "page through") || !strings.Contains(job4, "take") || !strings.Contains(job4, "skip") {
		t.Error("Job 4 must say the search is paged: page through with take and skip")
	}
	for _, banned := range []string{"may make a post public", "breaks links", "to hide an entry"} {
		if strings.Contains(strings.ToLower(text), banned) {
			t.Errorf("SKILL.md claims %q, which no help states", banned)
		}
	}
	// A read-only POST sends nothing under --dry-run, so no answer would come back.
	reads := []string{"is-slug-unique", "search-managed-social-posts", "search-managed-social-post-calendar"}
	for name, doc := range map[string]string{"SKILL.md": text, "worked-examples.md": string(ex)} {
		for _, line := range strings.Split(doc, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "wink ") || !strings.Contains(line, "--dry-run") {
				continue
			}
			for _, read := range reads {
				if strings.Contains(line, read) {
					t.Errorf("%s previews the read %q with --dry-run, which returns no answer: %s", name, read, line)
				}
			}
		}
	}
	if !strings.Contains(string(ex), "<date-time>") {
		t.Error("worked-examples.md must show the calendar range as <date-time>, the schema types it so")
	}
	if !strings.Contains(strings.ToLower(text[at:]), "no command to connect it again") {
		t.Error("the Safety section must say the CLI has no command to connect a disconnected platform again")
	}
	if !strings.Contains(job4, "which mode") {
		t.Error("Job 4 must tell the agent to ask the user which mode and say which one it set")
	}
}
