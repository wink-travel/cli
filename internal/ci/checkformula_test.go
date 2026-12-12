package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBrew stands in for Homebrew: it logs what it was asked and the environment it was given.
const fakeBrew = `#!/bin/bash
env >> "$FAKE_ENV"
if [[ "$1" == test || "$1" == audit || "$1" == install ]]; then echo "$1=${HOMEBREW_DEVELOPER:-}" >> "$FAKE_ENV.developer"; fi
case "$1" in
  list) [[ -n "${FAKE_INSTALLED:-}" ]] ;;
  tap) if [[ $# -eq 1 ]]; then echo "${FAKE_TAPPED:-}"; else echo "$*" >> "$FAKE_LOG"; fi ;;
  --prefix) echo "$FAKE_PREFIX" ;;
  *)
    echo "$*" >> "$FAKE_LOG"
    [[ "$1" != "${FAKE_BREAK:-}" ]] ;;
esac
`

type formulaCheck struct {
	out, environment string
	developer        string
	calls            []string
	err              error
}

// checkFormula runs check-formula.sh for the release 1.2.3, with an installed wink that reports a version.
func checkFormula(t *testing.T, reports string, env ...string) formulaCheck {
	t.Helper()
	root := t.TempDir()
	dir, log, seen := filepath.Join(root, "out"), filepath.Join(root, "log"), filepath.Join(root, "env")
	mustWrite(t, filepath.Join(root, "bin", "brew"), fakeBrew, 0o700)
	mustWrite(t, filepath.Join(root, "prefix", "bin", "wink"),
		"#!/bin/sh\necho 'wink "+reports+" (commit abc, built now)'\necho \"wink $*\" >> \"$FAKE_LOG\"\n", 0o700)
	mustWrite(t, filepath.Join(dir, "TAG"), "v1.2.3\n", 0o600)
	env = append([]string{
		"PATH=" + filepath.Join(root, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_LOG=" + log, "FAKE_ENV=" + seen, "FAKE_PREFIX=" + filepath.Join(root, "prefix"),
	}, env...)
	out, err := command(dir, env, repoPath(t, "scripts", "check-formula.sh"), dir)
	logged, _ := os.ReadFile(log)                    //nolint:gosec // a temp file
	environment, _ := os.ReadFile(seen)              //nolint:gosec // a temp file
	developer, _ := os.ReadFile(seen + ".developer") //nolint:gosec // a temp file
	calls := strings.Split(strings.TrimSuffix(string(logged), "\n"), "\n")
	return formulaCheck{out, string(environment), string(developer), calls, err}
}

const formulaName = "wink-travel/tap/wink-cli"

func TestCheckFormulaInstallsTestsAndRemoves(t *testing.T) {
	run := checkFormula(t, "1.2.3", "FAKE_TAPPED=wink-travel/tap")
	if run.err != nil {
		t.Fatalf("%v\n%s", run.err, run.out)
	}
	want := []string{
		"untap wink-travel/tap", "tap wink-travel/tap",
		"install " + formulaName, "wink --version", "test " + formulaName,
		"audit --strict --online " + formulaName,
		"uninstall " + formulaName, "untap wink-travel/tap",
		"developer off",
	}
	if got := strings.Join(run.calls, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

// Someone's own install on the agent stays.
func TestCheckFormulaUpgradesAnExistingInstallAndKeepsIt(t *testing.T) {
	run := checkFormula(t, "1.2.3", "FAKE_INSTALLED=1", "FAKE_TAPPED=wink-travel/tap")
	if run.err != nil {
		t.Fatalf("%v\n%s", run.err, run.out)
	}
	want := []string{
		"update", "upgrade " + formulaName, "wink --version", "test " + formulaName,
		"audit --strict --online " + formulaName, "developer off",
	}
	if got := strings.Join(run.calls, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

func TestCheckFormulaFailsOnAnOldBinaryAndStillCleansUp(t *testing.T) {
	run := checkFormula(t, "1.2.2")
	if run.err == nil {
		t.Fatalf("an old version passed:\n%s", run.out)
	}
	if got := strings.Join(run.calls, "\n"); !strings.HasSuffix(got, "wink --version\nuninstall "+formulaName+"\nuntap wink-travel/tap") {
		t.Errorf("what was installed must be removed:\n%s", got)
	}
}

func TestCheckFormulaAcceptsANewerRelease(t *testing.T) {
	if run := checkFormula(t, "1.10.0"); run.err != nil {
		t.Fatalf("redeploying an older release must pass: %v\n%s", run.err, run.out)
	}
}

func TestCheckFormulaFailsWhenHomebrewDoes(t *testing.T) {
	for _, step := range []string{"install", "test", "audit"} {
		if run := checkFormula(t, "1.2.3", "FAKE_BREAK="+step); run.err == nil {
			t.Errorf("a failing brew %s passed:\n%s", step, run.out)
		}
	}
}

// The formula is code from the tap, run on the agent: it gets no secret of the deployment. And Homebrew
// must not remove or clean up other packages of the machine on the way.
func TestCheckFormulaGivesHomebrewNoSecretsAndNoHousekeeping(t *testing.T) {
	run := checkFormula(t, "1.2.3", "GH_TOKEN=leak-1", "GHCR_TOKEN=leak-2", "bamboo_HOMEBREW_TAP_SECRET=leak-3",
		"COSIGN_PASSWORD=leak-4", "COSIGN_PRIVATE_KEY=leak-5")
	if run.err != nil {
		t.Fatalf("%v\n%s", run.err, run.out)
	}
	if run.environment == "" || strings.Contains(run.environment, "leak-") {
		t.Error("a secret of the deployment reached Homebrew")
	}
	for _, want := range []string{"HOMEBREW_NO_AUTOREMOVE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1"} {
		if !strings.Contains(run.environment, want) {
			t.Errorf("Homebrew was not given %s", want)
		}
	}
}

// "brew test" and "brew audit" are developer commands: they switch developer mode on, where "brew update"
// follows Homebrew's development branch, also when HOMEBREW_DEVELOPER is set. The script switches it off again.
func TestCheckFormulaSwitchesDeveloperModeOffAfterwards(t *testing.T) {
	for _, broken := range []string{"", "test", "audit"} {
		run := checkFormula(t, "1.2.3", "FAKE_BREAK="+broken)
		if got := strings.Join(run.calls, "\n"); !strings.HasSuffix(got, "\ndeveloper off") {
			t.Errorf("with a failing %q developer mode was left on:\n%s", broken, got)
		}
	}
}

// Nothing switched it on if no developer command ran.
func TestCheckFormulaLeavesDeveloperModeAloneBeforeTheChecks(t *testing.T) {
	run := checkFormula(t, "1.2.3", "FAKE_BREAK=install")
	if got := strings.Join(run.calls, "\n"); strings.Contains(got, "developer") {
		t.Errorf("developer mode was touched:\n%s", got)
	}
}

// Failing to switch it off is told, and does not fail a release that passed its checks.
func TestCheckFormulaWarnsWhenDeveloperModeStaysOn(t *testing.T) {
	run := checkFormula(t, "1.2.3", "FAKE_BREAK=developer")
	if run.err != nil {
		t.Fatalf("%v\n%s", run.err, run.out)
	}
	if !strings.Contains(run.out, "WARN: developer mode was not switched off") {
		t.Errorf("no warning:\n%s", run.out)
	}
}
