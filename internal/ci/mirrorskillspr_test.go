package ci

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// mirrorGH serves the head of master and the pull requests, and logs what writes. The request of the commit
// and the description of the pull request are kept for the tests to read.
const mirrorGH = `#!/bin/bash
args=$(tr '\n' ' ' <<< "$*")
case "$1 $2" in
  "pr list")
    [[ -z "${FAKE_LIST_FAIL:-}" ]] || exit 1
    while [[ $# -gt 0 ]]; do [[ "$1" != --jq ]] || jq -r "$2" <<< "${FAKE_PRS:-[]}"; shift; done ;;
  "api repos/wink-travel/wink-skills/git/ref/heads/mirror/"*)
    [[ -z "${FAKE_PROBE_FAIL:-}" ]] || { echo "gh: HTTP 403" >&2; exit 1; }
    [[ -n "${FAKE_BRANCH:-}" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; } ;;
  "api -X") echo "api $args" >> "$FAKE_LOG" ;;
  "api graphql")
    echo "graphql $args" >> "$FAKE_LOG"
    while [[ $# -gt 0 ]]; do [[ "$1" != --input ]] || cp "$2" "$FAKE_STATE/request.json"; shift; done
    echo def456 ;;
  "pr create")
    echo "create $args" >> "$FAKE_LOG"
    while [[ $# -gt 0 ]]; do [[ "$1" != --body-file ]] || cp "$2" "$FAKE_STATE/body.md"; shift; done
    echo https://github.com/wink-travel/wink-skills/pull/9 ;;
  *) echo "unexpected $args" >> "$FAKE_LOG"; exit 64 ;;
esac
`

type mirrorPR struct {
	t      *testing.T
	root   string
	cli    string
	skills string
	dir    string
}

// newMirrorPR makes a copy of the CLI repository tagged v1.2.3, a wink-skills repository to clone, and the
// directory the deployment has (TAG). The two https addresses of the script are redirected to them.
func newMirrorPR(t *testing.T) mirrorPR {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not installed")
	}
	m := newMirror(t)
	root := filepath.Dir(m.source)
	p := mirrorPR{t: t, root: root, cli: m.source, skills: m.target, dir: filepath.Join(root, "out")}
	cli := gitRepo{t: t, dir: p.cli}
	// The tag carries the mirror script, as the real one does.
	mustWrite(t, filepath.Join(p.cli, "scripts", "mirror-skills.sh"), readRepoFile(t, "scripts", "mirror-skills.sh"), 0o700)
	cli.git("add", "-A")
	cli.git("commit", "-q", "-m", "script")
	cli.git("tag", "v1.2.3")
	skills := gitRepo{t: t, dir: p.skills}
	skills.git("init", "-q", "-b", "master")
	skills.git("add", "-A")
	skills.git("commit", "-q", "-m", "init")
	mustWrite(t, filepath.Join(p.dir, "TAG"), "v1.2.3\n", 0o600)
	mustWrite(t, filepath.Join(root, "bin", "gh"), mirrorGH, 0o700)
	return p
}

func readRepoFile(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(repoPath(t, parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (p mirrorPR) run(env ...string) (string, string, error) {
	p.t.Helper()
	state, log := filepath.Join(p.root, "state"), filepath.Join(p.root, "log")
	if err := os.MkdirAll(state, 0o700); err != nil {
		p.t.Fatal(err)
	}
	out, err := command(p.dir, append(append([]string{
		"PATH=" + filepath.Join(p.root, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_STATE=" + state, "FAKE_LOG=" + log, "GH_TOKEN=t",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=url.file://" + p.cli + ".insteadOf",
		"GIT_CONFIG_VALUE_0=https://github.com/wink-travel/cli.git",
		"GIT_CONFIG_KEY_1=url.file://" + p.skills + ".insteadOf",
		"GIT_CONFIG_VALUE_1=https://github.com/wink-travel/wink-skills.git",
	}, isolatedGit...), env...), repoPath(p.t, "scripts", "mirror-skills-pr.sh"), p.dir)
	logged, readErr := os.ReadFile(log) //nolint:gosec // paths under t.TempDir()
	if readErr != nil && !os.IsNotExist(readErr) {
		p.t.Fatal(readErr)
	}
	return out, string(logged), err
}

func (p mirrorPR) state(name string) string {
	p.t.Helper()
	b, err := os.ReadFile(filepath.Join(p.root, "state", name)) //nolint:gosec // paths under t.TempDir()
	if err != nil {
		p.t.Fatal(err)
	}
	return string(b)
}

// request is what was sent to GraphQL.
type mirrorRequest struct {
	Variables struct {
		Repo, Branch, Head, Headline string
		FileChanges                  struct {
			Additions []struct{ Path string }
			Deletions []struct{ Path string }
		} `json:"fileChanges"`
	} `json:"variables"`
}

func TestMirrorSkillsPROpensOneWithOnlyTheMirroredFiles(t *testing.T) {
	p := newMirrorPR(t)
	out, logged, err := p.run()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	head, headErr := command(p.skills, isolatedGit, "git", "rev-parse", "HEAD")
	if headErr != nil {
		t.Fatal(headErr)
	}
	head = strings.TrimSpace(head)
	for _, want := range []string{
		"ref=refs/heads/mirror/1.2.3", "sha=" + head, "graphql", "create pr create",
		"--repo wink-travel/wink-skills", "--base master", "--head mirror/1.2.3",
		"--title chore: mirror the wink CLI skills of v1.2.3",
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("log lacks %q:\n%s", want, logged)
		}
	}
	if strings.Contains(logged, "merge") || strings.Contains(logged, "unexpected") {
		t.Errorf("the pull request is for the maintainers to merge:\n%s", logged)
	}

	var request mirrorRequest
	if err := json.Unmarshal([]byte(p.state("request.json")), &request); err != nil {
		t.Fatal(err)
	}
	if request.Variables.Repo != "wink-travel/wink-skills" || request.Variables.Branch != "mirror/1.2.3" || request.Variables.Head != head {
		t.Errorf("wrong target: %+v", request.Variables)
	}
	raw := p.state("request.json")
	sent := map[string]bool{}
	for _, a := range request.Variables.FileChanges.Additions {
		sent[a.Path] = true
	}
	for _, path := range []string{
		"skills/wink-cli/SKILL.md", "skills/wink-cli/references/auth.md", "skills/wink-cli-rates/SKILL.md",
		"README.md", ".prettierignore", ".mirror/wink-cli.sha256",
	} {
		if !sent[path] {
			t.Errorf("the commit lacks %s", path)
		}
	}
	for _, path := range []string{"wink-hotel-booking", "evals", "embed.go", "package.json"} {
		if strings.Contains(raw, path) {
			t.Errorf("the commit must not touch %s", path)
		}
	}
	if body := p.state("body.md"); !strings.Contains(body, "v1.2.3") || strings.Contains(body, "hand edit:") {
		t.Errorf("the description must name the release and report nothing:\n%s", body)
	}
}

// The mirror is run from the tag of the release, in a copy of this repository, and not from the deployment.
func TestMirrorSkillsPRMirrorsTheTagNotTheDefaultBranch(t *testing.T) {
	p := newMirrorPR(t)
	mustWrite(t, filepath.Join(p.cli, "skills/wink-cli/references/auth.md"), "# After the release\n", 0o600)
	cli := gitRepo{t: t, dir: p.cli}
	cli.git("add", "-A")
	cli.git("commit", "-q", "-m", "later")
	if out, _, err := p.run(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(p.state("request.json"), "After the release") {
		t.Error("the mirror must not hold what was merged after the tag")
	}
}

func TestMirrorSkillsPRLeavesWhatIsThere(t *testing.T) {
	// master already holds this mirror: nothing differs.
	up := newMirrorPR(t)
	if out, err := command(up.cli, isolatedGit, repoPath(t, "scripts", "mirror-skills.sh"), up.skills, "v1.2.3"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	gitRepo{t: t, dir: up.skills}.git("add", "-A")
	gitRepo{t: t, dir: up.skills}.git("commit", "-q", "-m", "mirror")
	// The header names the commit, which a copy of the tag has too.
	if out, logged, err := up.run(); err != nil || logged != "" {
		t.Errorf("an up to date mirror must write nothing: err=%v\n%s\n%s", err, logged, out)
	}

	open := newMirrorPR(t)
	if out, logged, err := open.run(`FAKE_PRS=[{"isCrossRepository":false}]`); err != nil || logged != "" {
		t.Errorf("an existing pull request must be left: err=%v\n%s\n%s", err, logged, out)
	}
}

// The repository is public: anyone can open a pull request from a fork branch with the same name.
func TestMirrorSkillsPRIsNotStoppedByAPullRequestFromAFork(t *testing.T) {
	p := newMirrorPR(t)
	out, logged, err := p.run(`FAKE_PRS=[{"isCrossRepository":true}]`)
	if err != nil || !strings.Contains(logged, "create pr create") {
		t.Errorf("the pull request must still be opened: err=%v\n%s\n%s", err, logged, out)
	}
}

func TestMirrorSkillsPRRemakesABranchLeftWithoutOne(t *testing.T) {
	p := newMirrorPR(t)
	out, logged, err := p.run("FAKE_BRANCH=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.HasPrefix(logged, "api api -X DELETE repos/wink-travel/wink-skills/git/refs/heads/mirror/1.2.3") {
		t.Errorf("the left branch must go first:\n%s", logged)
	}
}

// A hand edit is left as it is and reported: the pull request is still opened, and says so.
func TestMirrorSkillsPRReportsAHandEditInTheDescription(t *testing.T) {
	p := newMirrorPR(t)
	if out, err := command(p.cli, isolatedGit, repoPath(t, "scripts", "mirror-skills.sh"), p.skills, "v1.2.2"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustWrite(t, filepath.Join(p.skills, "skills/wink-cli-rates/SKILL.md"), "edited by hand\n", 0o600)
	gitRepo{t: t, dir: p.skills}.git("add", "-A")
	gitRepo{t: t, dir: p.skills}.git("commit", "-q", "-m", "mirror and an edit")
	out, logged, err := p.run()
	if err != nil {
		t.Fatalf("a hand edit must not stop the pull request: %v\n%s", err, out)
	}
	if !strings.Contains(logged, "create pr create") {
		t.Fatalf("no pull request:\n%s", logged)
	}
	if body := p.state("body.md"); !strings.Contains(body, "hand edit: skills/wink-cli-rates/SKILL.md") {
		t.Errorf("the description must carry the report:\n%s", body)
	}
	if strings.Contains(p.state("request.json"), "edited by hand") {
		t.Error("a hand edit must not be overwritten or sent")
	}
}

func TestMirrorSkillsPRRefusesWhatIsNotAStableRelease(t *testing.T) {
	for _, tag := range []string{"v1.2.3-rc1", "v1.2", "main", "v1.2.3\nv9.9.9", ""} {
		p := newMirrorPR(t)
		mustWrite(t, filepath.Join(p.dir, "TAG"), tag+"\n", 0o600)
		if out, logged, err := p.run(); err == nil || logged != "" {
			t.Errorf("%q: expected failure and no write, got err=%v\n%s\n%s", tag, err, logged, out)
		}
	}
}

func TestMirrorSkillsPRStopsWhenItCannotTell(t *testing.T) {
	for _, failure := range []string{"FAKE_LIST_FAIL=1", "GH_TOKEN="} {
		p := newMirrorPR(t)
		if out, logged, err := p.run(failure); err == nil || logged != "" {
			t.Errorf("%s: expected failure and no write, got err=%v\n%s\n%s", failure, err, logged, out)
		}
	}
}

// The mirror script is code of the tag. Bamboo hands every secret of the deployment over as bamboo_NAME, and none
// of them is its business: it runs in an empty environment.
func TestMirrorSkillsPRRunsTheMirrorScriptInAnEmptyEnvironment(t *testing.T) {
	p := newMirrorPR(t)
	script := readRepoFile(t, "scripts", "mirror-skills.sh")
	probe := "#!/usr/bin/env bash\nenv >&2\n" + strings.Replace(script, "#!/usr/bin/env bash\n", "", 1)
	mustWrite(t, filepath.Join(p.cli, "scripts", "mirror-skills.sh"), probe, 0o700)
	cli := gitRepo{t: t, dir: p.cli}
	cli.git("add", "-A")
	cli.git("commit", "-q", "-m", "probe")
	cli.git("tag", "-f", "v1.2.3")
	out, _, err := p.run("bamboo_WINK_SKILLS_SECRET=topsecret", "bamboo_CLI_RELEASE_SECRET=othersecret", "GH_TOKEN=tokenvalue")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "PATH=") {
		t.Fatalf("the probe did not run:\n%s", out)
	}
	for _, leaked := range []string{"topsecret", "othersecret", "tokenvalue", "bamboo_", "GH_TOKEN"} {
		if strings.Contains(out, leaked) {
			t.Errorf("the mirror script saw %q:\n%s", leaked, out)
		}
	}
}

// A rerun of an old deployment, or a hotfix on an old line, must not take wink-skills back.
func TestMirrorSkillsPRDoesNotMirrorAnOlderReleaseOverANewerOne(t *testing.T) {
	p := newMirrorPR(t)
	if out, err := command(p.cli, isolatedGit, repoPath(t, "scripts", "mirror-skills.sh"), p.skills, "v1.3.0"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	gitRepo{t: t, dir: p.skills}.git("add", "-A")
	gitRepo{t: t, dir: p.skills}.git("commit", "-q", "-m", "mirror v1.3.0")
	if out, logged, err := p.run(); err != nil || logged != "" {
		t.Errorf("an older release must write nothing: err=%v\n%s\n%s", err, logged, out)
	}
}

// Only "not found" means the branch is not there. A refusal or a fault is not a reason to go on.
func TestMirrorSkillsPRStopsWhenTheBranchCannotBeLookedUp(t *testing.T) {
	p := newMirrorPR(t)
	if out, logged, err := p.run("FAKE_PROBE_FAIL=1"); err == nil || strings.Contains(logged, "graphql") {
		t.Errorf("expected failure before any commit, got err=%v\n%s\n%s", err, logged, out)
	}
}

func TestMirrorSkillsPRNeverMergesOrPushes(t *testing.T) {
	content, err := os.ReadFile(repoPath(t, "scripts", "mirror-skills-pr.sh"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, banned := range []string{"gh pr merge", "gh pr review", "--admin", "--auto", "git push"} {
		if strings.Contains(text, banned) {
			t.Errorf("the script must never %q", banned)
		}
	}
	for _, want := range []string{"source_url=https://github.com/wink-travel/cli.git", "target_url=https://github.com/wink-travel/wink-skills.git"} {
		if !strings.Contains(text, want) {
			t.Errorf("the repositories must be cloned from fixed addresses: %q", want)
		}
	}
}
