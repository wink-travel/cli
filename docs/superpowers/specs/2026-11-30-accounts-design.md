# Accounts (#10): design

Status: approved 2026-11-30. Issue: https://github.com/wink-travel/cli/issues/10

## Intent
Almost every operation runs inside an account (a "managing entity": hotel, chain, agency, creator and so on), named by a path segment: `/api/managing-entity/{managingEntityIdentifier}/...`. A token names no account. A person or agent chooses one once per profile, can override it per command, and every later command fills it in.

Goals: #10's commands and acceptance criteria, and one account lookup that #11, #13 and #15 reuse.
Non-goals: the account-scoped commands of those issues; `{account}` in `wink api` (#11); partial name matching; a local cache of accounts.
Anti-goals: a command acting on an account other than the one named; wink guessing between two accounts; a script left waiting at a prompt.

## Constraints
- The platform's published API: `GET /api/managing-entity/list[?type=]` returns the accounts of the signed-in user as one array, not paged. `GET /api/managing-entity/{id}` returns one, and refuses a user who has no access (`403`). An `id` is a UUID. `uniqueId` is a short readable name.
- Both endpoints return the same published shape, flat, with `id`, `name`, `uniqueId`, `type` and `status` as strings at the top level. The schema does not mark `id` as required: (our call) an entry without one is never matched, selected or stored, and a single-account answer without one is an error.
- Public repository: obvious fakes only. No test reaches a real keychain or a wink.travel server.
- These are the first commands to use the refreshing login of #7.
- No new dependency for prompting.

## Approaches
What counts as naming an account:
- **Chosen:** the id, the `uniqueId`, or the whole name, ignoring case. Predictable.
- Rejected: partial names. Shorter to type, but a script could start failing, or pick another account, as the person's accounts change.
- Rejected: id or name only. Names often need quoting.

How a name is turned into an id:
- **Chosen:** looked up on each use. One more request, always current.
- Rejected: remembering name, type and status at `select`. `current` would work offline but could show a suspended account as active.
- Rejected: a local copy of the list. A stale match could send a change to the wrong account.

## Naming and finding an account
The same rules apply to `select <account>`, `get <account>`, `--account`, `WINK_ACCOUNT` and the profile's `account` setting.
- A value shaped like a UUID is the id. Nothing is looked up; the server checks access when it is used.
- Anything else is compared, ignoring case and nothing else, with the `id`, `uniqueId` and `name` of every listed account.
- One match: its id.
- No match: exit 5, pointing to `wink account list`.
- Several: when interactive, the person chooses; otherwise exit 2, listing each candidate's id, name, `uniqueId`, type and status.
- (Our call) An account outside the list can be named only by id.
- (Our call) Only a UUID is ever put in a request path, also when it came from the server.

Precedence: `--account`, then `WINK_ACCOUNT`, then the profile (unchanged). As today, the profile's account is ignored when the environment differs from the profile's. A command that needs an account and has none exits 2, saying what would give it one: `wink account select` (with the `--profile` or `--env` that command needs to reach the same profile) or `--account`. In another environment than the profile's it says to use a profile for that environment, as the profile's login is not used there either.

`--account` and `WINK_ACCOUNT` now accept spaces (they still refuse blank values and control characters). What is stored in a profile is unchanged: no spaces.

## Interactive use
- Interactive means standard input and standard error are both terminals. Standard output may be piped.
- The choice is a numbered list on standard error, sorted by name, showing name, `uniqueId`, type and status. A number picks. An empty line or end of input cancels (exit 1) and changes nothing. (Our call) Anything else asks again.
- Server text shown in the list or in messages is made safe for terminals.

## Commands
All use the login of the selected profile. Without one they exit 3. Output follows the existing output contract.

### `wink account list [--type TYPE]`
- Fields, in every format: `id`, `name`, `uniqueId`, `type`, `status`. Nothing else the server sends is shown; `get` has it.
- (Our call) `--type` is upper-cased and passed to the server, which judges it, so new types need no new release.
- No accounts is an empty list and exit 0.

### `wink account select [<account>]`
- No argument: the list to choose from when interactive, else exit 2. No accounts at all: exit 5.
- Then `GET /api/managing-entity/{id}` confirms access: `403` exits 4, `404` exits 5, and the profile is not changed.
- The id is stored as the profile's `account`, as the server writes it. An answer about another account exits 1. Result: the five list fields and `profile`.
- It changes nothing when interrupted before the write, or when the result cannot be shown (a bad `--jq`, `--template` or `--columns`).
- The profile it writes and the login it uses come from one reading of the config file.
- It exits 2, changing nothing, when `--env` or `WINK_ENV` names another environment than the profile's. Naming the profile's own environment is fine.
- `--account` is refused (exit 2). (Our call) With `WINK_ACCOUNT` set, it still stores the choice and warns that the variable overrides it.

### `wink account current`
- No account: exit 5.
- Otherwise it asks the server and shows the five list fields and (our call) `source`: `flag`, `environment` or `profile`.
- A refusal exits 4 and an unknown account 5, as from the server. A refusal also says what to change: `--account`, `WINK_ACCOUNT`, or the selection.

### `wink account get [<account>]`
- The whole entity, as the server sends it, which includes managers and payout bank details.
- No argument: the selected account, else exit 2.
- An argument beats `WINK_ACCOUNT` and the profile. An argument together with `--account` exits 2.

## For later commands
One function gives the id of the account a command acts on, applying the precedence and naming rules and returning the exit 2 above. #11, #13 and #15 call it and do not read the setting themselves.

## Testing
Tests first, against a fake platform. They cover: matching by each of id, `uniqueId` and name, and by case; no match; ambiguity when interactive and when not; flag, variable, profile and none, including another environment; `403` on `select` leaving the profile unchanged (exit 4); cancelling; an `id` from the server that is not a UUID; terminal control characters in names; no field outside the five in `list`.

## Also
README: the account commands, and how an account is named.

## Left to the builder
Package layout, type names, message wording, how commands obtain the API client.
