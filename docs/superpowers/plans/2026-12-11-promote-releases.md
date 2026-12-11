# Releasing by promoting a build: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deploying a `CLI-CLI` build to Production creates the tag and release notes and publishes the release.

**Architecture:** The build works out the version and notes and puts them in its artifact. The deployment, which has no checkout, records, signs, publishes and opens the changelog PR with scripts from that artifact. Each script is tested in `internal/ci` against fake `gh`/`cosign`/`docker` or a temporary git repository.

**Tech Stack:** Bash, git-cliff, goreleaser, cosign 3, gh, Bamboo YAML Specs, Go tests.

**Spec:** docs/superpowers/specs/2026-12-11-promote-releases-design.md

## Global Constraints

- Release tags are `^v[0-9]+\.[0-9]+\.[0-9]+$`; the repository is `wink-travel/cli`, default branch `master`.
- No secret in a file or on a command line. Bamboo variables are global; secret ones contain `SECRET` or `PASSWORD`.
- GitHub token: `CLI_RELEASE_SECRET` only. Tap: `HOMEBREW_TAP_SECRET`. Never `GITHUB_PRIVATE_ACCESS_KEY_SECRET` here.
- The deployment has no checkout: every script and file it uses is copied to `out/` by the build.
- Agents run macOS: scripts must work with `/bin/bash` 3.2 and BSD tools.
- No GitHub Actions.

## Review Focus

- A GitHub call that fails for another reason than "not found" must stop the run, never be read as "missing" (Tasks 3, 4).
- A promotion repeated after a failure at any step finishes without duplicating or replacing anything (Tasks 3-6).
- An existing annotated tag (v0.1.0 is one) resolves to its commit, not to the tag object (Task 3).
- Release notes with quotes, backticks and `$` reach GitHub and the changelog unchanged (Tasks 3, 6).
- A build of the changelog PR's merge succeeds but cannot be promoted (Tasks 2, 3).

---

### Task 1: Go 1.27.5

**Files:** Modify `go.mod` (and `tools/go.mod` only if the check below still reports 1.27.4).

- [ ] **Step 1:** Run `GOTOOLCHAIN=auto make vuln`. Expected: FAIL, standard library advisories fixed in go1.27.5.
- [ ] **Step 2:** Add `toolchain go1.27.5` below the `go` line.
- [ ] **Step 3:** Run `GOTOOLCHAIN=auto make ci`. Expected: PASS.
- [ ] **Step 4:** Commit `build: build with go 1.27.5`.

### Task 2: The version and notes of a build

**Files:** Create `scripts/release-version.sh`, `internal/ci/releaseversion_test.go`.

**Interfaces:**
- Produces: `release-version.sh <out dir>`, run at the repository root with full history and tags. It writes `TAG` (`vX.Y.Z`), `COMMIT` (full sha of HEAD), `PREVIOUS` (latest release tag below TAG, or empty), `NOTES.md` (git-cliff section starting `## [X.Y.Z] - date`, empty when it lists no commit) and `version.properties` (`version=X.Y.Z`).

- [ ] **Step 1: Failing tests** with a temporary repository (`gitRepo`, a copy of `cliff.toml`; skip without git-cliff, as `release_test.go` does):
  - `TestVersionBumpsFromTheCommits`: tag `v0.1.0`, then `feat: a` → TAG `v0.2.0`, PREVIOUS `v0.1.0`, NOTES has `## [0.2.0]` and `- A`, `version=0.2.0`.
  - `TestVersionWithOnlyBookkeepingStillBuilds`: only `build: x [no ci]` after `v0.1.0` → TAG `v0.1.1`, NOTES empty.
  - `TestVersionOfATaggedCommitIsItsTag`: HEAD tagged `v0.2.0` → TAG `v0.2.0`, PREVIOUS `v0.1.0`, NOTES not empty.
  - `TestVersionRefusesACommitBehindTheLatestRelease`: HEAD detached before the latest tag, untagged → fails naming the tag.
- [ ] **Step 2:** `go test ./internal/ci -run Version`. Expected: FAIL, script missing.
- [ ] **Step 3:** Write the script (`git-cliff --bumped-version`; next patch when it does not bump; `--unreleased --tag` or `--current` with `--strip header` for notes).
- [ ] **Step 4:** Same command. Expected: PASS.
- [ ] **Step 5:** Commit `ci: work out a build's version and notes`.

### Task 3: Record the release

**Files:** Create `scripts/record-release.sh`, `internal/ci/recordrelease_test.go`. Modify `scripts/upload-release.sh`, `internal/ci/upload_test.go`.

**Interfaces:**
- Consumes: Task 2's `TAG`, `COMMIT`, `PREVIOUS`, `NOTES.md`.
- Produces: `record-release.sh <dir>` (needs `GH_TOKEN`) leaves tag TAG on COMMIT and a GitHub release for it (draft if new). `upload-release.sh <dir>` publishes a draft as latest after `checksums.txt` is there.

- [ ] **Step 1: Failing tests** with a fake `gh` that logs writes:
  - creates a lightweight ref `refs/tags/v0.2.0` at COMMIT, then `release create v0.2.0 --draft --verify-tag` with the notes minus the `## ` heading, byte for byte (include quotes, backticks, `$HOME`).
  - refuses with no write at all: newer tag exists; TAG on another commit; TAG absent and latest tag differs from PREVIOUS; NOTES empty.
  - resumes: TAG on COMMIT and no release → creates only the release; both present → no write.
  - a tag lookup or `release view` failing with HTTP 500 → non-zero exit, no write.
  - tags are resolved to commits through `gh api repos/wink-travel/cli/commits/<tag> --jq .sha`.
  - upload: after the last upload a draft gets `release edit v1.2.3 --draft=false --latest`; a published release is not edited; a failed upload leaves the draft. A missing release fails at once.
- [ ] **Step 2:** `go test ./internal/ci -run 'Record|Upload'`. Expected: FAIL.
- [ ] **Step 3:** Write `record-release.sh` (list tags with `gh api --paginate repos/wink-travel/cli/git/matching-refs/tags/v`; only "release not found" means no release). Remove the wait loop and `WAIT_*` from `upload-release.sh`.
- [ ] **Step 4:** Same command. Expected: PASS.
- [ ] **Step 5:** Commit `ci: record a release when it is promoted`.

### Task 4: Sign at promotion, and finish an unsigned image

**Files:** Create `scripts/sign-release.sh`, `internal/ci/signrelease_test.go`. Modify `scripts/push-image.sh`, `internal/ci/image_test.go`.

**Interfaces:**
- Produces: `sign-release.sh <dir>` (needs `GH_TOKEN`, `COSIGN_PRIVATE_KEY`, `COSIGN_PASSWORD`; `<dir>/cosign.pub`) leaves a verified `<dir>/checksums.txt.bundle`.

- [ ] **Step 1: Failing tests:**
  - no bundle on the release → `cosign sign-blob --key env://COSIGN_PRIVATE_KEY` with the flags now in `.goreleaser.yaml`, then `verify-blob --key <dir>/cosign.pub ... --insecure-ignore-tlog`.
  - bundle on the release → `gh release download v1.2.3 -p checksums.txt.bundle`, verified, nothing signed.
  - failed verification → non-zero. Failed asset listing → non-zero, nothing signed.
  - image published and `cosign verify` fails → signs `image@<digest from imagetools inspect>` without building; published and verified → neither (change `TestImageAlreadyPublishedIsLeftAlone`).
- [ ] **Step 2:** `go test ./internal/ci -run 'Sign|Image'`. Expected: FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Same command. Expected: PASS.
- [ ] **Step 5:** Commit `ci: sign a release when it is promoted`.

### Task 5: The changelog pull request

**Files:** Create `scripts/changelog-pr.sh`, `internal/ci/changelogpr_test.go`.

**Interfaces:**
- Produces: `changelog-pr.sh <dir>` (needs `GH_TOKEN`): branch `release/X.Y.Z`, title `build: :bookmark: release version X.Y.Z [no ci]`.

- [ ] **Step 1: Failing tests** (model the fake on `publishformula_test.go`):
  - NOTES goes above the first `## [` of master's `CHANGELOG.md`; the rest is unchanged; committed with `createCommitOnBranch`; PR opened, never merged.
  - nothing is written when master already has `## [X.Y.Z]` or a PR from the branch exists in any state.
  - a branch without a PR is deleted and made again.
  - failing to read `CHANGELOG.md` or to list PRs → non-zero, no write.
- [ ] **Step 2:** `go test ./internal/ci -run Changelog`. Expected: FAIL.
- [ ] **Step 3:** Implement, following `publish-formula.sh`.
- [ ] **Step 4:** Same command. Expected: PASS.
- [ ] **Step 5:** Commit `ci: open the changelog pull request of a release`.

### Task 6: Wire it into Bamboo, remove release.bash

**Files:** Modify `bamboo-specs/bamboo.yml`, `.goreleaser.yaml` (remove `signs`, fix the header), `internal/ci/specs_test.go`, `internal/ci/cosignkey_test.go`, `cliff.toml` (comments), `CONTRIBUTING.md`, `README.md`, `bamboo-specs/README.md`. Delete `release.bash`, `internal/ci/release_test.go` (move any helper other tests use to `helpers_test.go`).

**Interfaces:** Consumes the four scripts of Tasks 2-5.

- [ ] **Step 1: Failing spec tests** (replace the tag filter test):
  - `CLI-CLI` has `polling` with `period: '180'`, no `tag:` trigger, no `COSIGN` in the build job.
  - build order: the on-master check fails (not skips) before anything from the checkout; `git fetch --quiet --tags`; `make ci`; `scripts/release-version.sh out`; local `git tag`; `goreleaser release --clean --skip=publish,sign`; smoke; `inject-variables` of `out/version.properties`, scope `RESULT`.
  - `out/` receives `record-release.sh`, `sign-release.sh`, `upload-release.sh`, `changelog-pr.sh`, `push-image.sh`, `publish-formula.sh`, `check-formula.sh`, `Dockerfile`, `cosign.pub`.
  - release name `${bamboo.inject.version}-${bamboo.buildNumber}`; no `build-success` trigger in the deployment; no `git push` in the specs.
  - deployment order: record, sign, upload, image, formula, formula check, changelog PR; the token is `${bamboo_CLI_RELEASE_SECRET:?`.
  - `inject` is added to the names `TestSpecsReadSecretsUnderNamesBambooHides` allows.
- [ ] **Step 2:** `go test ./internal/ci`. Expected: FAIL in the specs tests only.
- [ ] **Step 3:** Change the specs and `.goreleaser.yaml`, delete `release.bash`, update the documents (releasing = deploy a build to Production; token needs contents and pull request write and an organisation owner; troubleshooting = deploy again or fix forward).
- [ ] **Step 4:** `make ci && make snapshot`. Expected: PASS.
- [ ] **Step 5:** `git grep -n 'release\.bash' -- ':!docs' ':!CHANGELOG.md'`. Expected: no output.
- [ ] **Step 6:** Commit `ci: release by promoting a build to production`.
