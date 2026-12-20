# The publish skill Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `wink-cli-publish` skill that teaches an agent the publishing jobs of the `link-manager` and `social` command groups, bundled and routed to, with the studio skill pointing at it.

**Architecture:** Markdown, JSON fixtures and tests only; no Go production code. Task 1 adds the skill, its fixtures, its worked examples, the core Jobs row, the studio fixture move and the "nine skills" tests. Task 2 adds the studio skill's pointer, its version bump, the studio test that flips, and the docs counts.

**Tech Stack:** Embedded Markdown skills, `internal/skillkit` validators (domain rules, example check, deterministic trigger evals).

**Spec:** `docs/superpowers/specs/2026-12-20-publish-skill-design.md` (read its "Settled before building" section: the calls made there bind this plan).

## Global Constraints

- Branch `feat/29-publish-skill` off `master` (already created, the design is committed); the PR targets `master` and says "Part of #29" (it finishes item 1; item 5 and 6 stay open). Do not run GoReleaser, publish or tag.
- Domain-skill rules (`internal/skillkit/domain.go`): name `wink-cli-publish`; description starts with "Use when", has a sentence starting "Not for", at most 1024 characters; the first paragraph after the heading mentions `wink-cli`; the body mentions `--dry-run`; `SKILL.md` at most 130 lines counting every line, frontmatter included.
- Frontmatter as the other domain skills: `license: Apache-2.0`, the same `compatibility`, `metadata.version: "1.0.0"`. Do not change the validator or the cap.
- Every fenced `wink` command must resolve (example check). Every claim comes from the command's `--help` or `wink schema`; a claim you cannot find there is dropped. Ask the user for values (post text, platform, date, time zone, tone, titles, slugs); never invent them.
- The description does not say "affiliate". It names `wink-cli-studio` (shareable links and lists), `wink-cli-analytics` (reports), `wink-cli-property` (property content) and `wink-cli-settings` (webhooks, notifications, account administration) in its "Not for" sentence.
- If the content does not fit in 130 lines, cut in this order: the named list in Safety (the `jq` filter stays), a second trap per job, jobs 3 and 5 to a few lines, then move detail to `references/worked-examples.md`.
- Versions: new skill "1.0.0"; `wink-cli` 1.1.6 to 1.1.7; `wink-cli-studio` 1.0.0 to 1.0.1.
- Commit format `type(scope): subject` with the `Co-Authored-By` trailer from the session attribution. Verify with `go test ./...`, `go vet ./...`, `gofmt -l internal skills`, and `go tool -modfile=tools/go.mod golangci-lint run` (it works locally; the CI plan runs it).

## Review Focus

- "make a shareable link for this hotel" routes to `wink-cli-studio`, not publish (a near-miss in the publish fixture; the studio fixtures still pass).
- "post my hotel link to Instagram on Friday" routes to `wink-cli-publish`; it was a studio negative and must move (Task 1 fixtures).
- A bulk status change with a filter may reach more posts than the identifiers: the skill tells the agent to list the matches first and say how many will change (Task 1 content test).
- A short link's slug is checked with `is-slug-unique` before a create or an update (Task 1 content test).
- The CLI cannot connect a social platform: the skill says no command connects a platform and the CLI cannot do it, without naming another place or guessing a command (Task 1 content test).

---

### Task 1: the publish skill, its routing and its tests

**Files:**
- Create: `skills/wink-cli-publish/SKILL.md`, `skills/wink-cli-publish/references/worked-examples.md`, `skills/evals/wink-cli-publish.json`
- Modify: `skills/wink-cli/SKILL.md` (Jobs table row, version), `skills/evals/wink-cli-studio.json` (move the Instagram prompt), `internal/skillkit/bundled_test.go`, `internal/cmd/skills_install_all_test.go`

**Interfaces:**
- Consumes: `skillNamed(t *testing.T, name string) Skill` and `fileOf(s Skill, path string) ([]byte, bool)` in `bundled_test.go`; the fixture format `{"skill","positive":[string],"nearMiss":[{"prompt","expect"}],"negative":[string]}` with at least 5 positive, 2 near-miss and 1 negative entries; the guard that a fixture prompt must not quote its description.
- Produces: the bundled skill `wink-cli-publish` that Task 2's studio pointer names.

- [ ] **Step 1: Write the failing tests.**
  - `bundled_test.go`: rename `TestBundledSetIsExactlyTheEightSkills` to `...TheNineSkills` and add `"wink-cli-publish"` to `want` (sorted, between `wink-cli-property` and `wink-cli-rates`).
  - `skills_install_all_test.go`: rename the two `TestInstallAllEight…` tests to `TestInstallAllNine…` and every `8` to `9`.
  - `TestPublishSkillCarriesItsTraps` in `bundled_test.go`: `skillNamed(t, "wink-cli-publish")`, `SKILL.md` (check `ok`) contains `is-slug-unique`, `--dry-run`, `customizationIdentifier`, `"link-manager"`, `"social"`, `mode`, `No command connects a platform`, `PUT`, and each of the four destructive command names: `remove-syndication-entry`, `shortened-url remove`, `remove-syndication-category`, `remove-managed-social-settings-connection`; a Safety section (check the index of `## Safety` and `t.Fatal` when it is missing) that has a line with both `destructive` and `--dry-run`; `references/worked-examples.md` contains `## 1.`, `## 2.` and `## 3.`; the description does not contain `affiliate`.
  - `skills/evals/wink-cli-publish.json`: positives (proposed, tune the skill's description before the prompts): "put my hotel link on my WinkLinks page", "move this entry to the top of my page", "shorten this URL and pick the slug", "is this short link name still free", "change the colours of my WinkLinks page", "tag my page entries with a category", "schedule an Instagram post for Friday", "pause my scheduled Facebook posts", "show my social posts for next month", "set who gets the social notification emails". Near-misses: "make a shareable link for this hotel" expects `wink-cli-studio`; "how many people clicked my links last month" expects `wink-cli-analytics`. Negatives: "book me a flight to Lisbon", "write a poem about the sea". Prompts must paraphrase, not quote, the description.
  - `skills/evals/wink-cli-studio.json`: remove the negative "post my hotel link to Instagram on a schedule" and add it as a near-miss with expect `wink-cli-publish`; add the negative "tell me the weather in Lisbon".

- [ ] **Step 2: Run** `go test ./internal/skillkit ./internal/cmd`. Expected: FAIL: the bundled set lacks `wink-cli-publish`, the install tests find 8 rows, the fixtures name an unknown skill.

- [ ] **Step 3: Read the real commands.** For every `link-manager` and `social` command, read `wink <command> --help` and `wink schema <command>`. Note required fields, what is destructive, and each trap in the spec's list. Drop any claim you cannot find there.

- [ ] **Step 4: Write `skills/wink-cli-publish/SKILL.md`** with the structure of `wink-cli-studio`: frontmatter; a heading; a first paragraph that names `wink-cli` and says every command acts on the account in force; a discovery block (`wink commands --group link-manager`, `--group social`, one `wink schema`); the five jobs of the spec as numbered read, `--dry-run`, then change sequences with the traps; a Safety section with `wink commands --json | jq -r '.[] | select(.destructive and (.group == "link-manager" or .group == "social")) | .command'`, a line that destructive commands are previewed with `--dry-run` and run only after the user approves (with one example), the routine-feeling commands that are not marked destructive, and the line about saying what changes and on which account; a pointer to `references/worked-examples.md`. Description: "Use when the user wants to publish or promote…" with six to eight quoted phrases, then "Covers link-manager entry, shortened-url, tag, design and social post, settings, connection.", then a "Not for" sentence as in the global constraints. Write `references/worked-examples.md` with three examples as in the spec, each previewed with `--dry-run`.

- [ ] **Step 5: Route to it.** In `skills/wink-cli/SKILL.md` add one Jobs row (putting links on the WinkLinks page, short links, scheduled Facebook and Instagram posts | `wink-cli-publish`) and set `version: "1.1.7"`.

- [ ] **Step 6: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`, `go tool -modfile=tools/go.mod golangci-lint run`. Expected: all pass. Fix the skill's wording (not the fixtures) until the trigger evals pass, including every existing studio and neighbour fixture; check `wc -l` is at most 130 and the description at most 1024 characters.

- [ ] **Step 7: Commit**

```bash
git add skills internal docs/superpowers
git commit -m "feat(skills): add the publish skill (#29)"
```

### Task 2: the studio pointer, versions and counts

**Files:**
- Modify: `skills/wink-cli-studio/SKILL.md` (description clause, version), `README.md:369`, `CONTRIBUTING.md:45`, `internal/skillkit/bundled_test.go`

**Interfaces:**
- Consumes: the bundled `wink-cli-publish` from Task 1; `Skill.Description`.
- Produces: nothing.

- [ ] **Step 1: Write the failing tests.** In `TestStudioSkillCarriesItsTraps` replace the check that the description does not name `wink-cli-publish` with the opposite: the sentence starting "Not for" contains `wink-cli-publish`; the description is still at most 1024 characters and does not contain "no skill covers them yet".

- [ ] **Step 2: Run** `go test ./internal/skillkit -run StudioSkillCarriesItsTraps`. Expected: FAIL.

- [ ] **Step 3: Implement.** Studio description: replace "or WinkLinks pages, shortened URLs and social posts (no skill covers them yet)" with "or WinkLinks pages, shortened URLs and social posts (wink-cli-publish)"; version 1.0.1. `README.md:369`: add `wink-cli-publish` to the list, "seven" to "eight" domain skills, "all eight" to "all nine". `CONTRIBUTING.md:45`: "those eight" to "those nine". Change nothing else in those files.

- [ ] **Step 4: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`, `go tool -modfile=tools/go.mod golangci-lint run`. Expected: all pass, including every trigger fixture.

- [ ] **Step 5: Commit**

```bash
git add skills README.md CONTRIBUTING.md internal/skillkit/bundled_test.go
git commit -m "feat(skills): point the studio skill at the publish skill (#29)"
```
