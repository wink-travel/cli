# Two Bamboo Plans Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace `WS-CLI`, `WS-CLIE`, `WS-CLIA` and **Staging CLI** with one nightly plan, `WS-CLI`, leaving the release as it is.

**Architecture:** One YAML plan document with three jobs in one stage. The two jobs that act on staging start with the same guard, between `# >>> master only` and `# <<< master only`, which a test runs against a local git repository.

**Tech Stack:** Bamboo YAML Specs, bash, Go tests in `internal/ci`.

**Spec:** `docs/superpowers/specs/2026-12-11-bamboo-plans-design.md`

## Global Constraints

- `WP-CLI` and the **CLI** deployment do not change.
- Plan key `WS-CLI`, name `CLI nightly`, cron `0 0 2 ? * *`, no polling trigger, no deployment.
- Job keys: `JOB1` (Checks), `E2E` (Smoke), `AGENT` (Agent), all in one stage.
- The test scripts and the failure email do not change.
- The issue token is read as `bamboo_GITHUB_PRIVATE_ACCESS_KEY_SECRET` (renamed in Bamboo on 2026-12-11); the other variables do not change.
- This repository is public: secrets are read as `$bamboo_NAME`, never inline, never in a file.

## Review Focus

- A run by hand of a commit that is not on `master`: smoke and agent pass without running anything from the checkout.
- A shallow checkout of a commit on `master` (what Bamboo makes): it is not mistaken for an unmerged one.
- `master` moved after the run was queued: the older commit still counts as on `master`.
- GitHub cannot be reached: the guard fails the job, it does not skip and pass.
- The agent skipped or could not run: no issue is opened.

---

### Task 1: One nightly plan

**Files:**
- Modify: `bamboo-specs/bamboo.yml` (header comment; every document before `PRODUCTION (WP)`)
- Modify: `internal/ci/specs_test.go`
- Create: `internal/ci/masteronly_test.go`

**Interfaces:**
- Produces: `jobSection(t, name string) string` in `specs_test.go`: the nightly plan's text from the top-level line `<name>:` to the next top-level line.

- [ ] **Step 1: Write the failing tests**

In `specs_test.go`: `TestSpecsCreateBranchPlansOnlyByHand` wants 2. `TestSpecsDeclareOnlyPlansOfTheCLI` also allows the job keys `E2E` and `AGENT`. `TestSpecsReadSecretsUnderNamesBambooHides` drops its exception for `GITHUB_PRIVATE_ACCESS_KEY`. Replace the three `TestNightly*` tests with:

- `TestNightlyPlanRunsEverythingAt0200`: `planSection(t, "CLI")` contains `name: CLI nightly`, `expression: 0 0 2 ? * *`, and `- Checks`, `- Smoke`, `- Agent`; it contains none of `polling:`, `shared: true`, `ANTHROPIC`, `API_KEY`. The whole file contains none of `WS-CLIE`, `WS-CLIA`, the keys `CLIE` and `CLIA`, `Staging CLI`, `source-plan: WS-`.
- `TestNightlyChecksAlsoPackage`: `jobSection(t, "Checks")` contains `make ci` then `make snapshot`, and no `bamboo_` variable.
- `TestNightlySmokeJob`: `jobSection(t, "Smoke")` requires `bamboo_E2E_STAGING_CLIENT_ID`, `bamboo_E2E_STAGING_CLIENT_SECRET` and `bamboo_GITHUB_PRIVATE_ACCESS_KEY_SECRET` as `${NAME:?`, runs `make e2e`, reports on `bamboo_buildFailed`, and keeps `pattern: e2e-report.txt`.
- `TestNightlyAgentJob`: the assertions of today's two agent tests (variables, `make e2e-agent`, the issue title, label, intro and script call, the exit file saying `1`, no `bamboo_buildFailed`, both artifact patterns), on `jobSection(t, "Agent")`.

`masteronly_test.go`, extracting the blocks as `cosignKeySteps` does:

```go
func TestStagingJobsRunOnlyForCommitsOnMaster(t *testing.T)
// two identical blocks, one in Smoke and one in Agent, each before ". scripts/ci-env.sh".
// Remote: a temp repository with two commits on master and one on a side branch. The fixed URL is
// pointed at it with GIT_CONFIG_COUNT=1, GIT_CONFIG_KEY_0=url.<dir>.insteadOf,
// GIT_CONFIG_VALUE_0=https://github.com/wink-travel/cli.git.
// Run "set -euo pipefail\n" + block + "\necho RAN" in a clone at each commit:
//   head of master            -> exit 0, output has RAN
//   older commit of master    -> exit 0, output has RAN
//   head of master, --depth 1 -> exit 0, output has RAN
//   the side branch commit    -> exit 0, output has SKIPPED and not RAN
//   remote removed            -> non-zero exit, no RAN, no SKIPPED
```

- [ ] **Step 2: Run them and see them fail**

Run: `go test ./internal/ci/ -run 'Specs|Nightly|StagingJobs'`
Expected: FAIL: the new tests find no jobs and no guard blocks.

- [ ] **Step 3: Rewrite the nightly part of `bamboo.yml`**

One section headed `# ======================== NIGHTLY (WS) ========================`: the plan document and its permissions document (today's `WS-CLI` permissions). Keep the comments about the variables, the exit codes and `WS-E2E`. Notifications and `branches` as today's `WS-CLI`; `concurrent-build-plugin` as today.

- Checks: checkout, then `. scripts/ci-env.sh staging`, `make ci`, `make snapshot`. No artifacts.
- Smoke: today's `WS-CLIE` job (tasks, final task, artifact), the guard at the top of its main script.
- Agent: today's `WS-CLIA` job, the same way.

The guard, in each of the two:

```bash
set -euo pipefail

# >>> master only
# Unmerged code (a run by hand of a pull request) must not act on staging or use the Claude
# subscription. Nothing from the checkout runs before this. Fixed URL: not the checkout's origin.
url=https://github.com/wink-travel/cli.git
if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
  git fetch --quiet --unshallow "$url" master
fi
git fetch --quiet "$url" master
if ! git merge-base --is-ancestor HEAD FETCH_HEAD; then
  echo "SKIPPED: this commit is not on master"
  exit 0
fi
# <<< master only
```

- [ ] **Step 4: Run the tests and parse the file**

Run: `go test ./internal/ci/ && ruby -ryaml -e 'YAML.load_stream(File.read("bamboo-specs/bamboo.yml"))'`
Expected: PASS, and no parse error.

- [ ] **Step 5: Commit**

`git commit -m "ci: run the checks and both e2e suites from one nightly plan"`

### Task 2: Remove the release candidates and update the docs

**Files:**
- Delete: `scripts/rc-version.sh`, `internal/ci/rcversion_test.go`
- Modify: `.goreleaser.yaml:33`, `Makefile:51`, `cliff.toml:1`, `README.md:356`, `CONTRIBUTING.md:7,55-57`, `bamboo-specs/README.md`

- [ ] **Step 1: Delete and trim**

`version_template` becomes `'{{ incpatch .Version }}-snapshot'`. If `rcversion_test.go` holds a helper another test uses, move it to `helpers_test.go`.

- [ ] **Step 2: Update the docs**

- `bamboo-specs/README.md`: two rows in the table; step 1 needs `syft` for the nightly build (`git-cliff` only so that the release tests are not skipped); the variable table and the e2e sections name `WS-CLI`, its jobs and `GITHUB_PRIVATE_ACCESS_KEY_SECRET` (still shared with other repositories, now hidden); drop the "free plan key" sentence; say that a run by hand of a commit off `master` runs the checks only.
- `CONTRIBUTING.md`: a custom revision run of `WS-CLI` runs the checks only; drop the **Staging CLI** sentence.
- `README.md`, `CONTRIBUTING.md:7`: `git-cliff` is for the release tests.

- [ ] **Step 3: Verify**

Run: `make ci && make snapshot && git grep -nE 'WS-CLIE|WS-CLIA|Staging CLI|rc-version|RC_VERSION' -- . ':!docs/superpowers' ':!CHANGELOG.md' ':!internal/ci/specs_test.go'`
Expected: both targets pass; the search prints nothing.

- [ ] **Step 4: Commit**

`git commit -m "ci: remove the release candidates and describe the two plans"`

## By hand, in Bamboo

- **Before the merge:** delete the **Staging CLI** deployment. It reads an artifact that `WS-CLI` stops making.
- **After the merge, before 02:00:** delete `WS-CLIE` and `WS-CLIA`.
- **Then:** run `WS-CLI` once by hand and read all three jobs. The specs cannot be tested from the repository.
