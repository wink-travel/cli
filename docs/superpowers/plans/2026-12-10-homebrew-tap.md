# Homebrew Install Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every stable release publishes `Formula/wink-cli.rb` to `wink-travel/homebrew-tap` and checks that it installs.

**Architecture:** The `WP-CLI` build renders the formula from the tag and the signed `checksums.txt`. The **CLI** deployment publishes it by pull request after the release files and the image, then installs it on the agent.

**Tech Stack:** Bash, `gh`, Homebrew, Bamboo YAML Specs, Go tests in `internal/ci`.

**Spec:** `docs/superpowers/specs/2026-12-10-homebrew-tap-design.md`

## Global Constraints

- Formula `wink-cli` (class `WinkCli`), binary `wink`, file `Formula/wink-cli.rb` in `wink-travel/homebrew-tap`.
- Four systems: darwin and linux, amd64 and arm64.
- Stable tags only: `^v[0-9]+\.[0-9]+\.[0-9]+$`.
- The tap's default branch is `master`; it takes only signed commits through a squash-merged pull request.
- Secret `HOMEBREW_TAP_SECRET`, read as `${bamboo_HOMEBREW_TAP_SECRET:?...}`; never inline, never printed.
- The deployment has no checkout: it runs only what the build copied to `out/`.
- Scripts run under macOS: `bash` 3.2 compatible, `set -euo pipefail`, a header comment like `scripts/upload-release.sh`.
- Tests use the helpers of `internal/ci/helpers_test.go` and fake commands on `PATH`, as `upload_test.go` does.

## Review Focus

1. A redeploy of an older release: the tap keeps the newer formula, and the step succeeds with a message (Task 2).
2. A run that stopped halfway left a branch or an open pull request: the next run finishes the job (Task 2).
3. The tap cannot be read (bad token, rate limit): the step fails; it is not taken for "no formula yet" (Task 2).
4. The install check runs tap code on the agent: it must see no deployment secret (Task 3).
5. `wink-cli` is already installed for the agent's user: the check must not uninstall it (Task 3).

---

### Task 1: Render the formula

**Files:** Create `scripts/render-formula.sh`, `internal/ci/formula_test.go`

**Interfaces:** `scripts/render-formula.sh <dir>` reads `<dir>/TAG` and `<dir>/checksums.txt` and writes the formula to stdout. Non-zero exit and empty stdout on any error.

- [ ] **Step 1: Failing tests**
  - `TestFormulaHasEverySystem`: with TAG `v1.2.3` and four checksum lines of distinct digests (plus windows and sbom lines), the output has `class WinkCli < Formula`; each URL `https://github.com/wink-travel/cli/releases/download/v1.2.3/wink_1.2.3_<os>_<arch>.tar.gz` followed by its own `sha256`, inside the matching `on_macos`/`on_linux` and `on_arm`/`on_intel` block; `license "Apache-2.0"`; `bin.install "wink"`; `generate_completions_from_executable(bin/"wink", "completion", shells: [:bash, :zsh, :fish])`; `assert_match version.to_s, shell_output("#{bin}/wink --version")`. No `windows`.
  - `TestFormulaIsValidRuby`: `ruby -c` accepts it (skip if `ruby` is absent).
  - `TestFormulaRefusesBadInput`: tags `v1.2.3-rc.1`, `1.2.3`, empty; a missing checksum line for one system; a digest that is not 64 hex characters. Each fails with empty stdout.
- [ ] **Step 2:** `go test ./internal/ci -run Formula` fails (no script).
- [ ] **Step 3:** Write the script. Validate everything before printing. `desc "Command-line interface for the Wink Platform"`, `homepage "https://github.com/wink-travel/cli"`.
- [ ] **Step 4:** Tests pass.
- [ ] **Step 5: Real Homebrew check.** Render from the v0.1.0 `checksums.txt` (`gh release download v0.1.0 -p checksums.txt` into a scratch directory) into a throwaway local tap (`brew tap-new wink-travel/scratch --no-git`), then `brew install`, `brew test`, `brew audit --strict --online`, then uninstall and untap. All pass. If Homebrew cannot read the version from the URL, add `version "<X.Y.Z>"` and a test for it; if audit calls it redundant, leave it out.
- [ ] **Step 6:** Commit `build: render the Homebrew formula from a release`.

### Task 2: Publish to the tap

**Files:** Create `scripts/publish-formula.sh`, `internal/ci/publishformula_test.go`

**Interfaces:** `GH_TOKEN=... publish-formula.sh <dir>` reads `<dir>/TAG` and `<dir>/wink-cli.rb`. Exit 0 when merged, unchanged, or the tap is newer. The tap's version is the `/releases/download/v<X.Y.Z>/` of its file on `master`. Branch `wink-cli-<X.Y.Z>`; commit and pull request title `wink-cli <X.Y.Z>`.

- [ ] **Step 1: Failing tests** with a fake `gh` that records its calls:
  - no file on `master` (HTTP 404): branch made from `master`'s head, one `createCommitOnBranch` with `expectedHeadOid` and the base64 of the file, one pull request, `gh pr merge --squash --delete-branch --match-head-commit <new oid>`.
  - older file on `master`: the same.
  - identical file: no write at all, exit 0.
  - tap `0.10.0`, release `0.9.0`: no write, exit 0, says the tap is newer. Tap `0.9.0`, release `0.10.0`: publishes.
  - read fails with HTTP 401 or 500: non-zero, no write. A tap file with no readable version: the same.
  - the branch already exists: it is deleted (which closes its pull request), made again from `master`, and a new pull request is opened.
  - the merge fails once, then succeeds: exit 0. It fails every time: non-zero (attempts and pause settable as `MERGE_ATTEMPTS`, `MERGE_SECONDS`).
- [ ] **Step 2:** `go test ./internal/ci -run PublishFormula` fails.
- [ ] **Step 3:** Write the script; compare versions with `sort -V`.
- [ ] **Step 4:** Tests pass.
- [ ] **Step 5:** Commit `build: publish the formula to the tap`.

### Task 3: Check the install

**Files:** Create `scripts/check-formula.sh`, `internal/ci/checkformula_test.go`

**Interfaces:** `check-formula.sh <dir>` reads `<dir>/TAG`. Uses `wink-travel/tap/wink-cli`.

- [ ] **Step 1: Failing tests** with a fake `brew` and a fake installed `wink`:
  - not installed: tap (fresh), `install`, `wink --version`, `test`, `audit --strict --online`, `uninstall`, in that order.
  - already installed: `upgrade` in place of `install`, and no `uninstall` or `untap`.
  - `wink --version` shows an older version: non-zero, and what it installed is still uninstalled.
  - it shows a newer version than the tag (older release redeployed): succeeds.
  - the fake `brew` sees none of `GH_TOKEN`, `GHCR_TOKEN`, `bamboo_HOMEBREW_TAP_SECRET`, `COSIGN_PASSWORD`.
- [ ] **Step 2:** `go test ./internal/ci -run CheckFormula` fails.
- [ ] **Step 3:** Write it. Drop secrets with the same loop as `scripts/smoke-release.sh`. Run the binary at `$(brew --prefix wink-cli)/bin/wink`, not the one on `PATH`.
- [ ] **Step 4:** Tests pass.
- [ ] **Step 5:** Commit `build: check that the published formula installs`.

### Task 4: Wire into Bamboo and document

**Files:** Modify `bamboo-specs/bamboo.yml` (production build and `Production` environment), `bamboo-specs/README.md`, `internal/ci/specs_test.go`, `README.md`

- [ ] **Step 1: Failing test** `TestReleasePublishesTheFormula`, in this order within the production part of the specs: `echo "$tag" > out/TAG`, `scripts/render-formula.sh out > out/wink-cli.rb`; then in the deployment `bash ./upload-release.sh .`, `bash ./push-image.sh .`, `GH_TOKEN="${bamboo_HOMEBREW_TAP_SECRET:?`, `bash ./publish-formula.sh .`, `bash ./check-formula.sh .`. Both scripts are copied to `out/`.
- [ ] **Step 2:** `go test ./internal/ci -run PublishesTheFormula` fails.
- [ ] **Step 3:** Edit the specs: after rendering, `ruby -c out/wink-cli.rb`; two new script tasks after the image task, each with `export PATH="/opt/homebrew/bin:$PATH"`. Update the descriptions that say what the deployment does.
- [ ] **Step 4:** `go test ./internal/ci` passes.
- [ ] **Step 5: Docs.** `bamboo-specs/README.md`: the table row, the variable, the token (`contents: write` and `pull requests: write` on `wink-travel/homebrew-tap` only; set it before the next release), Homebrew on the agent, and under "When something fails" that rerunning the deployment is safe. `README.md`: replace the *Planned* brew line with a Homebrew paragraph at the top of Quick start (install and upgrade, completions included).
- [ ] **Step 6:** `make ci` passes. Commit `ci: publish the Homebrew formula on release`.

## After the merge (not code)

- Validate `bamboo.yml` in Bamboo (user).
- The user sets `HOMEBREW_TAP_SECRET`.
- The README promises `brew install`, so publish v0.1.0 right away: download its `checksums.txt` and bundle, verify with `cosign verify-blob --key cosign.pub`, write `TAG`, render, then run `publish-formula.sh` and `check-formula.sh`. Ask the user before this: it merges into the tap.
- Linux amd64: `docker run --rm --platform linux/amd64 homebrew/brew` with install, `wink --version`, `brew test`.
- zsh completion: `wink <TAB>` in a new shell.
