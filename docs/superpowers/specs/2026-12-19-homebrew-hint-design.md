# Homebrew hint in the wink-cli skill (design)

Status: proposed. Item 4 of #29. Size: a small change.

## Why

`skills/wink-cli/SKILL.md` section 1 tells an agent what to offer when `wink` is missing: a release download, `go install` or the container image. It does not mention Homebrew, which the README gives as the first way to install and which `v0.2.0` shipped (`brew install wink-travel/tap/wink-cli`, with tab completion). An agent on a Mac or Linux machine with `brew` should offer it first.

## What exists

- The formula is `wink-cli` in `wink-travel/homebrew-tap`. #28 verified it on Apple silicon (install, `wink --version`, `brew test`, `brew audit --strict --online`). Intel, Linux amd64 and `brew upgrade` are not verified yet.
- The README documents Homebrew as available, not planned, and the update notice already says how to upgrade the way the user installed it.

## Approaches

- **A. One bullet in the existing list, first, only when `brew` is on the PATH (chosen).** Same shape as the other options, and it does not change the "ask first" rule.
- **B. A separate paragraph on Homebrew.** Rejected: more text for one command.
- **C. Wait for #28 to finish on every platform.** Rejected: the README already documents it, and the skill offers it only as one option that the user approves, with other ways listed beside it.

## Design

- `SKILL.md` section 1: first bullet, "If `brew` is on the PATH (macOS and Linux), Homebrew: `brew install wink-travel/tap/wink-cli`; it also installs tab completion. To upgrade later, `brew update && brew upgrade wink-cli`." The command goes in the existing `text` block with the `go install` and `docker` lines.
- `metadata.version` goes from "1.1.4" to "1.1.5", so `wink skills update` refreshes installs.
- A test in `internal/skillkit/bundled_test.go` pins that the skill offers `brew install wink-travel/tap/wink-cli`, mentions `brew update && brew upgrade wink-cli`, and still says to ask before installing.

## Non-goals

No claim that Intel or Linux installs are verified, no change to the README, the formula or the `go install` and download options, no edit to the other skills.

## Left to the builder

The exact wording, and whether the upgrade line fits in the bullet or the `text` block.
