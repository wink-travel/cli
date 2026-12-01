# Command generator (#13): design

Status: approved, 2026-12-01; rule 6 of Names added the same day. Issue: https://github.com/wink-travel/cli/issues/13

## Intent
A person or an agent calls a platform operation by name, such as `wink webhooks list`, without knowing its path. The commands are generated from the vendored specs, so they follow what is deployed instead of drifting from it.

Goals: every operation in `specs/` is exactly one command; names that read well; a spec update shows in a diff which commands appear, go or are renamed.
Non-goals: query options, request bodies, uploads, `--paginate` and request headers (#14); shortcuts (#15); the command catalog (#16); `--dry-run` and confirmation (#17); completion (#21); MCP names (#18).
Anti-goals: a command renamed or dropped without it showing in review; a request sent without something the operation requires; a generated command that behaves differently from `wink api` on the same request.

## Constraints
- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer.
- `specs/` is never edited by hand.
- Builds run on Bamboo with `make ci`. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.

## Approaches
- **Chosen:** the generator writes a table with one entry per operation into `internal/cmd/generated/`; one hand-written builder turns entries into commands. A spec update gives a short diff, and #14, #16 and #17 change behaviour in one place. A one-off needs a case in the builder.
- Rejected: full command code per operation. 562 near-identical blocks, all rewritten by any change of behaviour.
- Rejected: reading the specs when wink starts. About 13.7 MB on every run, names that change without a diff, and against #13.

Command names:
- **Chosen:** a few general cleanups plus a short list of overrides.
- Rejected: following the spec closely (awkward names stay); naming all 562 by hand (every new operation waits for a name).

## Names
`wink <group> <resource> <verb>`. The rules, in order:
1. group: the spec file's name.
2. resource: the operation's tag in kebab case, without leading words that repeat the group, its last word singular (`analytics` and `settings` stay).
3. verb: the operationId without a `_N` suffix and without `-as-<group>`. The resource, or an ending of it, is taken out when it directly follows the first word (so `load-event` of resource `webhook-event` becomes `load`); a resource of two or more words also when it comes later (`create-draft-guest-room` becomes `create-draft`). Words are never taken from anywhere else, so a name may be long but does not lose its meaning (`social post show-managed-social-post`).
4. `load` becomes `show`.
5. `show` becomes `list` when the words taken out were plural: `show-webhooks` is `list`, `show-bookings-by-state` is `list-by-state`.
6. After the verb is worked out, leading words of the resource that say the group again, singular or plural, are left out: `wink channel-manager ping`, `wink webhooks list`, `wink webhooks event show`. (Changed 2026-12-01, after approval, at the maintainer's request.)

Overrides are a hand-written file. Each names an operation by group and operationId, records its method and path, and gives a resource, a verb or both. A resource given there is not shortened by rule 6. Generation fails, naming the operations, when two commands get one name, when a name clashes with a built-in command or global flag, or when an override's operation is gone or has another method or path (a `_N` suffix can move between operations). Nothing is renamed silently.

On today's specs the rules leave three clashes. (Our call) They are named:
| Operation | Command |
|---|---|
| `DELETE /api/shopping-cart/{shoppingCartIdentifier}` | `booking-engine shopping-cart delete` |
| `DELETE /api/shopping-cart` (all of the user's carts) | `booking-engine shopping-cart delete-all` |
| `GET …/extranet/booking/list` | `extranet booking list-hotel-bookings` |
| `POST …/extranet/booking/grid` | `extranet booking search-hotel-bookings` |
| `GET /api/managing-entity/name` | `settings managing-entity is-name-unique` |
| `POST /api/managing-entity-name-check` | `settings managing-entity verify-name` |

(Our call) Only clashes are overridden. Awkward but truthful names stay, such as `webhooks show-events`.

## Arguments
- `managingEntityIdentifier` is filled from the account in force (`--account`, `WINK_ACCOUNT`, profile; names are looked up as in `wink api`). With none, exit 2. `--account` on a command without it is exit 2.
- (Our call) The last other parameter of the path is the positional argument, also when words follow it: `wink webhooks rotate-secret <id>`. The issue says "trailing"; this reads better.
- Parameters before it are required flags, in kebab case without `-identifier` or `-id` (`--room-type`). Other accounts, such as `affiliateManagingEntityIdentifier`, are ordinary parameters.
- (Our call) Three operations never take the account in force, because doing so could act on an account nobody named: `settings managing-entity remove` (deletes the account) and `settings manager accept-invite` and `reject-invite` (the account is the one that invited you). Their account id is the positional argument, as an id.
- Generation fails for a `{managingEntityIdentifier}` under a path prefix it does not know (today `/api/managing-entity/`, `/api/public/`, `/api/cal/property/` and `/api/manager/invite/`), so that a new meaning is looked at.
- A value is sent as one escaped path segment. Empty, `.`, `..` or holding a slash is exit 2.

## What works before #14
(Our call) Every operation gets its command now. A command whose operation requires a body or a query parameter, or takes an upload, exits 2 before anything is sent and shows the `wink api` call to use instead. Today that is 311 of 562; 251 work. An optional body or query parameter is not offered: none is sent.

**Nothing asks for confirmation**, as with `wink api`: a `delete` runs as soon as it is typed, until #17.

## Hosts, help and output
- The host follows the spec's server: `integrations` for `channel-manager`, `api` otherwise. A server the generator does not know fails generation.
- (Our call) The one-line help is the first sentence of the description, as summaries such as "List" say little. `--help` adds the whole description, the method and path, and an example. Text from a spec is made safe for a terminal.
- (Our call) Deprecated operations are generated and marked as such.
- Output is that of `wink api`: JSON unless a flag or setting says otherwise, also on a terminal; other kinds of answer as they come. A write that got no answer says it may have arrived.

## Generating
- `make generate` reads `specs/` and the overrides and writes the whole of `internal/cmd/generated/`, removing files it no longer makes. Output is the same for the same input, formatted, and marked "DO NOT EDIT".
- A test, part of `make ci`, generates in memory and fails on any difference, a missing file or an extra one. So `make specs` is followed by `make generate`.

## Acceptance
- A test counts commands against the operations of the specs: each maps to exactly one.
- Golden tests on a small fixture spec cover naming, arguments, refusals and files.
- A test runs generated commands against a fake server, including account filling and escaping.
- The README documents the commands and what does not work yet.
- By hand, by a maintainer: `wink webhooks list` against staging. (The issue says `settings webhook list`; webhooks have their own group.)

## Left to the builder
Package layout and types, the overrides file's format, how the table is split into files, and how the command tree is built without slowing startup noticeably.
