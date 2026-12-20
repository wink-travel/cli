# The publish skill for the wink CLI (design)

Status: proposed. Item 1 of #29, second of two skills (the first, `wink-cli-studio`, merged in #127). Size: a project (one skill, one core-skill change, a pointer edit in the studio skill, tests and fixtures).

## Intent and why

After an affiliate has a shareable link or a curated list (studio), the next jobs are to put it in front of people: on the WinkLinks page, as a short link, as a scheduled Facebook or Instagram post. The CLI has 32 such commands (`link-manager` 22, `social` 10) and no skill teaches them. An agent asked "put this hotel link on my WinkLinks page and post it to Instagram on Friday" has to find the commands among about 600, learn the order, and learn the traps: an update that replaces the whole entry, a slug that must be checked first, a bulk status change over a filter, a platform it cannot connect.

The user said all affiliates would ask an agent for these jobs, and chose a second skill for the "publish and promote" half (see the studio design, approach B). The user then asked to dive in, with no further questions: every call below is mine and marked.

## Goals, non-goals, anti-goals

- **Goals:** a `wink-cli-publish` skill, job-shaped like the other domain skills, that routes publishing requests to the right commands and carries what the commands do not make obvious. It passes the domain-skill validation, the example check and the trigger evals; the bundled set grows from eight to nine; the studio skill names it.
- **Non-goals:** finding suppliers, making shareable links and curated lists (`wink-cli-studio`); reports and numbers (`wink-cli-analytics`); new commands; connecting a social platform (no command does it); changes to the validator or the 130-line cap.
- **Anti-goals:** a skill that lists commands; a skill that invents post text, titles or slugs; overlap with studio so that "make a link" and "put my link on the page" swap places; claiming behaviour the help does not state.

## Approaches

The split was settled for #29 (studio and publish, by the affiliate's journey). Left open here was how to shape the five kinds of work inside publish:

- **A. By command group** (entry, shortened-url, tag, design, social post, social settings, connection). Rejected: it follows the command tree, and a request such as "put it on my page" crosses three groups.
- **B. By job, five jobs (chosen).** Each job is a read, then `--dry-run`, then change sequence with its traps. If the content does not fit in 130 lines, jobs 3 and 5 shrink first.
- **C. Two skills again, WinkLinks and social.** Rejected for now: it doubles the routing surface and the neighbour edits, and the two share the customization identifier and the `WINK_LINKS` platform. Revisit if the cap forces it.

## Constraints

- Domain-skill rules (`internal/skillkit/domain.go`): name starts with `wink-cli-`; description starts with "Use when", has a "Not for" sentence, at most 1024 characters; the first paragraph mentions `wink-cli`; the body mentions `--dry-run`; at most 130 lines counting every line.
- Same format as the others (`SKILL.md` plus `references/worked-examples.md`, Apache-2.0, `metadata.version` "1.0.0"). Every fenced `wink` example must resolve to a real command.
- Nothing the README marks as planned is documented as available.

## Design

### The skill

`skills/wink-cli-publish/SKILL.md`. Every command acts on the account in force, except `shortened-url is-slug-unique` (`POST /api/shortened-url/unique`), which takes no account: `--account` on it fails.

| Job | Commands it leans on |
|---|---|
| 1. Put something on the WinkLinks page, and order it | `link-manager entry`: the `create-transactional-url-…` and `create-transactional-list-…` shortcuts (the id of a studio link or list), `copy-shortened-url`, `create-syndication-entry`, `update-syndication-entry`, `sort-syndication-entry-list`, `list-syndication-entries` |
| 2. Make or fix a short link | `link-manager shortened-url` (`is-slug-unique`, `consume-external-url`, `update`, `list`, `show`, `remove`) |
| 3. Change the page's look, and tag entries | `link-manager design`, `link-manager tag` |
| 4. Schedule and manage social posts | `social post` |
| 5. Social settings and a platform connection | `social settings`, `social connection` |

Traps to carry, each read from `--help` and `wink schema` at design time and re-read by the builder:

- **Entries:** `create-syndication-entry` needs `title`, `contentUrl`, `descriptions`, `sort` and `type` (one of WEB_LINK, MAP, GRID, CARD, FILE, QUOTE, POST, LOCKED). The two `create-transactional-…` shortcuts take only `identifier` (and `kind` for a link), so use them for a studio link or list instead of building the body. `update-syndication-entry` is a `PUT` that replaces the entry, so read it first and send it whole. `sort-syndication-entry-list` is a `PATCH` and takes a list of `{id, index}`. Archive (`publishStatus` ARCHIVED, `list-syndication-entries --status`) instead of removing; `remove-syndication-entry` is permanent.
- **Short links:** check the slug with `is-slug-unique` before `update` or any create (a `POST` that only reads). `update` is a `PUT` that needs `descriptions`, `title`, `type` and `uniqueId`. `consume-external-url` fetches a page and creates the link from it; `createPost` is a flag on it, so ask before setting it. `remove` is permanent.
- **Design and tags:** `upsert-syndication-settings` replaces the settings and needs `customizationIdentifier` and `itemDisplay`; the identifier comes from `wink settings customization show-primary-application-configuration` (it fails when no customization is primary). Read `show-syndication-settings` first and send the whole body back. `remove-syndication-category` is destructive.
- **Posts:** `create-managed-social-post` needs `customizationIdentifier`, `platform` (WINK_LINKS, FACEBOOK, INSTAGRAM), `postType`, `type`, `scheduledDate`, `timezone`, `toneOfVoice` and `descriptions` (each with `name`, `language`, `description`) and the link in `link.url`. Ask the user for the platform, the text, the date, the time zone and the tone; never invent them. `update-managed-social-post` is a `PATCH` but requires the same fields again. `update-managed-social-post-status` is a bulk change: `status` is required, `mode` is ALL or PAGE, and with a `filter` it may reach more posts than `postIdentifiers`. List the matches with `search-managed-social-posts` first and say how many will change. Confirm with the user before setting APPROVED or PUBLISHED.
- **Settings and connection:** `create` and `update` of the managed social settings both require `customizationIdentifier`, `notificationEmail`, `notificationName`, `creators`, `postTypes` and `tones`. `remove-managed-social-settings-connection` is destructive. No command connects a platform: tell the user the CLI cannot do it (name no other place).
- A **Safety** section holds the `wink commands --json | jq` filter for the destructive commands of the `link-manager` and `social` groups, and names the ones that feel routine but are not marked destructive (every `PUT` and `PATCH`, the status change, `upsert`, `sort`).

`references/worked-examples.md`: three examples (put a studio link on the page and order it; shorten and rename a link; schedule an Instagram post and check it), each with `--dry-run` first.

### Boundary with the neighbours

- `wink-cli-studio` keeps finding, connecting, shareable links and curated lists. Its "Not for" sentence now names `wink-cli-publish` for WinkLinks pages, short links and social posts, and its fixtures move the Instagram prompt to a near-miss that expects `wink-cli-publish`.
- `wink-cli-publish` says: not for finding suppliers, making a shareable link or a list (`wink-cli-studio`), reports and numbers (`wink-cli-analytics`), property content and photos (`wink-cli-property`), webhooks, notifications and account administration (`wink-cli-settings`).
- No other neighbour's description changes. If one would pass 1024 characters, shorten its wording, not the clause.

### Integration

- `skills/wink-cli/SKILL.md`: one row in the Jobs table ("Putting links on the WinkLinks page, short links, scheduled Facebook and Instagram posts | `wink-cli-publish`"); `metadata.version` 1.1.6 to 1.1.7.
- `skills/wink-cli-studio/SKILL.md`: the "Not for" pointer and version 1.0.0 to 1.0.1.
- `skills/evals/wink-cli-publish.json`: positive prompts (one per job, two paraphrases for jobs 1 and 4), near-misses that expect `wink-cli-studio` ("make a shareable link for this hotel") and `wink-cli-analytics`, and negatives.
- Tests that pin "eight" move to nine (`TestBundledSetIsExactlyTheEightSkills`, the install tests and their names); `CONTRIBUTING.md` and `README.md` counts and skill list; the studio test that says the description must not name `wink-cli-publish` becomes its opposite.

## What is left to the builder

The trigger phrases; the exact wording of each trap; whether a trap is dropped because the help does not state it; which job content moves to `references/worked-examples.md` if the cap bites; the near-miss prompts.

## Verification

`go test ./...`, `go vet ./...`, `gofmt -l`, and `make ci` (golangci-lint runs locally with `go tool -modfile=tools/go.mod golangci-lint run`); the trigger evals; the example check; a read of every command's `--help` against what the skill says. No staging run.

## Settled before building

Calls I made (mark any you disagree with):
- The skill never invents post text, titles, slugs or dates; it may offer a draft only when the user asks, and shows it before any create. This is the default I proposed and the user did not change.
- The description does not say "affiliate": the commands act on any account. The skill is written for the affiliate's flow.
- The studio pointer, the studio fixture change and the "eight to nine" counts ship in the same PR, so no commit leaves the repo with a skill that points nowhere.
- Whether `autoApprove` or the status enum makes a post go public is not stated in the help. The skill tells the agent to read the settings, report the `autoApprove` value and confirm APPROVED or PUBLISHED with the user, and claims nothing more.
- The Safety section's jq filter covers both groups (`.group == "link-manager" or .group == "social"`).
