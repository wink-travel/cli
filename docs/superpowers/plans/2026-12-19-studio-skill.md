# The studio skill Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `wink-cli-studio` skill that teaches an agent the affiliate jobs of the `studio` command group, bundled and routed to, with the neighbouring skills pointing at it.

**Architecture:** Markdown, JSON fixtures and tests only; no Go production code. Task 1 adds the skill, its fixtures, its worked examples, the core Jobs row and the "eight skills" tests. Task 2 adds the "Not for" pointers in the two neighbours, version bumps and the docs counts.

**Tech Stack:** Embedded Markdown skills, `internal/skillkit` validators (domain rules, example check, deterministic trigger evals).

**Spec:** `docs/superpowers/specs/2026-12-19-studio-skill-design.md` (read its "Settled before building" section: the calls made there bind this plan).

## Global Constraints

- Branch `feat/29-studio-skill` off `master`; PR targets `master` and says "Part of #29". Do not run GoReleaser, publish or tag.
- Domain-skill rules (`internal/skillkit/domain.go`): name `wink-cli-studio`; description starts with "Use when", has a sentence starting "Not for", at most 1024 characters; the first paragraph after the heading mentions `wink-cli`; the body mentions `--dry-run`; `SKILL.md` at most 130 lines counting every line, frontmatter included.
- Frontmatter as the other domain skills: `license: Apache-2.0`, the same `compatibility`, `metadata.version: "1.0.0"`. Do not change the validator or the cap.
- Every fenced `wink` command must resolve (example check). Every claim comes from the command's `--help` or `wink schema`; a claim you cannot find there is dropped. Ask the user for values (messages, dates, adults, names); never invent them.
- The skill's "Not for" says "WinkLinks pages, shortened URLs and social posts (no skill covers them yet)" and does not name `wink-cli-publish`. Do not document anything the README marks as planned as available.
- If the content does not fit in 130 lines, cut in this order: the named list in Safety (the `jq` filter stays), a second trap per job, then move detail to `references/worked-examples.md`.
- `catalog list-embeddable-inventories` stays out unless its help shows a trap.
- Versions: new skill "1.0.0"; `wink-cli` 1.1.5 to 1.1.6; `wink-cli-distribution` 1.0.5 to 1.0.6; `wink-cli-analytics` 1.0.1 to 1.0.2.
- Commit format `type(scope): subject` with the `Co-Authored-By` trailer from the session attribution. Verify with `go test ./...`, `go vet ./...`, `gofmt -l internal skills`.

## Review Focus

- "which affiliates sell my hotel and what commission do they get" routes to `wink-cli-distribution`, not studio (a near-miss in the studio fixture; the existing distribution fixtures still pass).
- A property search needs an itinerary: the skill tells the agent to ask for dates and adults (Task 1 content test).
- A rejected connection request can be re-applied only after 90 days (Task 1 content test).
- Every destructive studio command is covered by the Safety filter, and the skill says `--dry-run` before them (Task 1 content test pins the filter and `--dry-run`).
- "post my hotel link to Instagram on a schedule" does not route to studio (a negative; the publish side has no skill yet).

---

### Task 1: the studio skill, its routing and its tests

**Files:**
- Create: `skills/wink-cli-studio/SKILL.md`, `skills/wink-cli-studio/references/worked-examples.md`, `skills/evals/wink-cli-studio.json`
- Modify: `skills/wink-cli/SKILL.md` (Jobs table row, version), `internal/skillkit/bundled_test.go`, `internal/cmd/skills_install_all_test.go`

**Interfaces:**
- Consumes: `skillNamed(t *testing.T, name string) Skill` and `fileOf(s Skill, path string) ([]byte, bool)` in `bundled_test.go`; the fixture format `{"skill","positive":[string],"nearMiss":[{"prompt","expect"}],"negative":[string]}` with at least `minPositive`, `minNearMiss` and `minNegative` entries.
- Produces: the bundled skill `wink-cli-studio` that Task 2's neighbours point at.

- [ ] **Step 1: Write the failing tests.**
  - `bundled_test.go`: rename `TestBundledSetIsExactlyTheSevenSkills` to `...TheEightSkills` and add `"wink-cli-studio"` to `want` (sorted).
  - `skills_install_all_test.go`: rename the two `TestInstallAllSeven…` tests to `TestInstallAllEight…` and every `7` to `8`.
  - `TestStudioSkillCarriesItsTraps` in `bundled_test.go`: `skillNamed(t, "wink-cli-studio")`, `SKILL.md` (check `ok`) contains `itinerary`, `adults`, `90-day`, `CURATED`, `--dry-run`, `.group == "studio"`, and `introductoryMessage`; `references/worked-examples.md` contains `## 1.`, `## 2.` and `## 3.`; the description contains `WinkLinks` in a sentence starting "Not for" and does not contain `wink-cli-publish`.
  - `skills/evals/wink-cli-studio.json`: positives (proposed, tune the skill's description before the prompts): "find hotels in Lisbon that I could sell as an affiliate", "show me the newest suppliers on the platform", "search the available suppliers by city and country", "ask this hotel to let me sell their rooms", "what became of my connection request to that supplier", "apply again now that my request was rejected", "make a shareable link for this hotel", "build a curated list of my favourite hotels", "change the order of the hotels in my list". Near-misses: "which affiliates sell my hotel and what commission do they get" expects `wink-cli-distribution`; "how many bookings did my affiliate links bring this month" expects `wink-cli-analytics`. Negatives: "post my hotel link to Instagram on a schedule", "book me a flight to Lisbon", "write a poem about the sea". Prompts must paraphrase, not quote, the description.

- [ ] **Step 2: Run** `go test ./internal/skillkit ./internal/cmd`. Expected: FAIL: the bundled set lacks `wink-cli-studio`, the install tests find 7 rows, the fixture names an unknown skill, and `TestCoreSkillRoutesToEveryDomainSkill` stays green until the skill exists.

- [ ] **Step 3: Read the real commands.** For every `studio` command except `studio analytics`, read `wink <command> --help` and `wink schema <command>` and note: required fields, what is destructive, and each trap in the spec's list (itinerary, 90-day cool-off, CURATED only, `available` false, required body fields). Drop any claim you cannot find there.

- [ ] **Step 4: Write `skills/wink-cli-studio/SKILL.md`** with the structure of `wink-cli-distribution`: frontmatter; a heading; a first paragraph that names `wink-cli` and says every command acts on the account in force (the affiliate company); a discovery block (`wink commands --group studio`, a search, one `wink schema`); the four jobs of the spec (find, connect, shareable link, curated list) as numbered read, `--dry-run`, then change sequences with the traps; a Safety section with `wink commands --json | jq -r '.[] | select(.destructive and .group == "studio") | .command'`, the routine-feeling commands that are not marked destructive, and the line about saying what changes and on which account; a pointer to `references/worked-examples.md`. Description: "Use when the user is an affiliate…" with six to eight quoted phrases, then "Covers studio available-supplier, property-search, connect-with-supplier, sales-channel, link-transactional and transactional-list." (a later ruling dropped `catalog`: the design keeps it out), then a "Not for" sentence naming `wink-cli-distribution` (the property's side), `wink-cli-analytics`, `wink-cli-reservations` and `wink-cli-settings`, and "WinkLinks pages, shortened URLs and social posts (no skill covers them yet)". Write `references/worked-examples.md` with three examples as in the spec, each previewed with `--dry-run`.

- [ ] **Step 5: Route to it.** In `skills/wink-cli/SKILL.md` add one Jobs row (selling other people's properties as an affiliate: find suppliers, ask to connect, shareable links, curated lists | `wink-cli-studio`) and set `version: "1.1.6"`.

- [ ] **Step 6: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`. Expected: all pass. Fix the skill's wording (not the fixtures) until the trigger evals pass; check `wc -l` is at most 130 and the description at most 1024 characters.

- [ ] **Step 7: Commit**

```bash
git add skills internal docs/superpowers
git commit -m "feat(skills): add the studio skill for affiliates (#29)"
```

### Task 2: neighbours, versions and counts

**Files:**
- Modify: `skills/wink-cli-distribution/SKILL.md`, `skills/wink-cli-analytics/SKILL.md` (description clause, version), `README.md:369`, `CONTRIBUTING.md:45`, `internal/skillkit/bundled_test.go`

**Interfaces:**
- Consumes: the bundled `wink-cli-studio` from Task 1; `Skill.Description`.
- Produces: nothing.

- [ ] **Step 1: Write the failing test** `TestNeighboursPointToStudio` in `bundled_test.go`: the descriptions of `wink-cli-distribution` and `wink-cli-analytics` each contain `wink-cli-studio` inside the sentence that starts "Not for", and are at most 1024 characters.

- [ ] **Step 2: Run** `go test ./internal/skillkit -run NeighboursPointToStudio`. Expected: FAIL for both.

- [ ] **Step 3: Implement.** Distribution: add to its "Not for" sentence the affiliate's own searches, connection requests and links (`wink-cli-studio`); it is at 998 characters, so shorten other wording to fit, changing no meaning; version 1.0.6. Analytics: add finding suppliers, connection requests and shareable links (`wink-cli-studio`); version 1.0.2. `README.md:369`: add `wink-cli-studio` to the list, "six" to "seven" domain skills, "all seven" to "all eight". `CONTRIBUTING.md:45`: "those seven" to "those eight".

- [ ] **Step 4: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`. Expected: all pass, including every existing trigger fixture.

- [ ] **Step 5: Commit**

```bash
git add skills README.md CONTRIBUTING.md internal/skillkit/bundled_test.go
git commit -m "feat(skills): point the distribution and analytics skills at the studio skill (#29)"
```
