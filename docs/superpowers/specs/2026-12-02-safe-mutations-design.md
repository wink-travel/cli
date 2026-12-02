# Safe mutations (#17): design

Status: approved, 2026-12-02. Issue: https://github.com/wink-travel/cli/issues/17. Builds on the command generator (#13) and query options and `--data` (#14, part 1).

## Intent
Since #14 about 260 more commands change data, and they run as soon as they are typed. A person or an agent should be able to see exactly what a command would send, and a command that is hard to undo should not run by accident, least of all when nobody is watching.

Goals: `--dry-run` shows the request and sends nothing, not even a lookup; a destructive command asks first on a terminal and refuses without one unless told; every change leaves a line in the transcript.
Non-goals: confirmation for every command that changes data (Option A of the discussion: only the destructive ones ask); confirmation for `wink api`; an undo; an audit log; a setting in the configuration file that makes every command ask; `--dry-run` for `wink auth`, `wink account` and `wink config`; comparing a request with the current state of the platform; the machine-readable catalog (#16), which will read the destructive mark from the table.
Anti-goals: a dry run that sends anything at all, a lookup of an account or the refresh of a login included; a destructive command that is sent without a yes; a yes that comes from anything but `--yes` or `WINK_ASSUME_YES` (a missing terminal is never a yes); a new destructive operation that gets into the specs unnoticed; a secret in what is shown or said.

## Constraints
- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer, except what is said here. A usage mistake is exit 2.
- `specs/` and `internal/cmd/generated/` are never edited by hand.
- Builds run on Bamboo with `make ci`. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.

## Approaches
- **Chosen:** `--dry-run` is enforced in the one HTTP client (`internal/api`). With it on, `Do` sends nothing and does not ask the login for a token: it hands back the request it would have sent, headers redacted. Every request wink makes goes through that client, the lookup of an account by name included, so "nothing is sent" holds for any command, also for one that is written later.
- Rejected: a check in the send step of each command. The lookup of an account and the refresh of a login would be real requests in a dry run, and a command that forgets the check would send for real.
- Confirmation is the same either way: a mark in the generated table, asked for by the builder in `internal/cmd`.

## Dry run
- `--dry-run` is accepted by the generated commands and by `wink api`. The other commands (`auth`, `account`, `config`, `version`) refuse it with exit 2.
- Everything that is checked before sending is still checked: arguments, options, `--data`, the account setting. A dry run therefore also finds the mistakes. It needs no login, and works when logged out.
- The answer is one JSON object on standard output, in the usual output formats (`-o`, `--jq`), exit 0: `dryRun` (true), `method`, `url` (the server of the profile, with the query), `headers` (sorted; `Authorization`, cookies and headers named like a key, secret or token are `[redacted]`, and the login's token is shown as `Bearer [redacted]`), `body` (the JSON value, or null), `destructive` (generated commands only) and `account`.
- (Our call) The request shown is the first one as the client builds it, before any token, redirect or retry: it holds the headers that a real request has by default (`Accept`, `Wink-Version`, `User-Agent`, and `Content-Type` when there is a body) and `Authorization: Bearer [redacted]` where the login's token would go. A test keeps that equal to the request that a real run sends, apart from the token.
- (Our call) `Do` in a dry run returns an error of its own kind that carries this request. The command that sent the request shows it. The lookup of an account by name goes through the same `Do`, gets that error, and the account step turns it into the marker below; no other part needs to know about the dry run.
- (Our call) An account given as an id is in the URL as it is. An account given as a name cannot be looked up, since nothing is sent: the URL holds a marker such as `<id of account "Fake Hotel One">`, and `account` says that it is a name that a real run looks up. No account at all is exit 2, as always.
- (Our call) The body is shown as it would be sent, and may hold secrets that the person gave; it goes to standard output only, and the README says so. `--paginate` shows the first request and says that pages follow. `--include` makes no sense with `--dry-run` and is exit 2.
- A destructive command in a dry run asks nothing and says `destructive: true`. (Our call) A dry run does not read `WINK_ASSUME_YES`, so that a bad value does not break it.
- (Our call) `wink api` shows the same object without `destructive`, redacted the same way. `--dry-run` is an option of the generated commands and of `wink api` only, so that every other command refuses it as an unknown option, which is exit 2 like any wrong option.

## Destructive operations
- (Our call) Every `DELETE` is destructive. Others are named in a hand-written file, `internal/generate/destructive.yaml`, one entry for each: group, operationId, method and path (the way overrides record them). Generation fails, naming the entries, when an entry's operation is gone or has another method or path, and when it is a `DELETE` already. The table gets the mark `Destructive`.
- (Our call) The first list, for review: `cancel-hotel-booking`, the cancels and the refunds of the travel-agent and user bookings (`cancel`, `cancel-group-booking`, `request-refund`, `immediate-refund`, `immediate-group-refund`), `rotate-secret`, `webhooks delivery cancel` and `redeliver-dead`, the two `replace-…-sales-channels`, `payment withdrawal initiate`, `bank-account add` and `upsert`, `revolut add-payout-account` and `upsert-payout-account` (they decide where money goes), `settings manager accept-invite` (it grants access), `update-owner` and `update-status` of a managing entity, and `remove-managed-social-settings-connection`. About 70 commands in all with the `DELETE`s.
- (Our call) So that a new destructive operation does not slip in, the file has a second list of operations that were looked at and are not destructive. Generation fails, naming the operation, for a command that is not a `DELETE` and whose id, resource, verb or path holds a word that starts like one of these (see `suspiciousStems` in `internal/generate/marks.go`): cancel, refund, revoke, rotate, withdraw, purge, reset, disable, reject, remove, delete, replace, redeliver, expire, terminate, deactivate, suspend, transfer, payout, grant, invite, owner, checkout, charge, toggle, or is one of the words void, pay, active, when it is in neither list. A duplicate entry in one list fails too. A spec update that adds one is therefore stopped until somebody has decided. (Today `resend-confirmation-email`, `redeliver`, `send-test-event` and the like are on the second list.)

## Asking
- Asked after every check and the account step, immediately before sending. On a terminal (standard input and standard error) the prompt goes to standard error: the command, the method and path with the values in it, and the account: always the id it resolved to, and also the name when it was given as one. Only `y` and `yes` in any case say yes; anything else, an empty line and the end of input are no.
- (Our call) A no is exit 1, "Cancelled", and nothing was sent. Without a terminal, also when standard input was used for `--data -`, it is exit 2 and the message says to pass `--yes` or to set `WINK_ASSUME_YES`.
- `--yes` is a global option and `WINK_ASSUME_YES` a variable (a true or false value as Go reads it; any other is exit 2). Either one says yes. They are accepted by every command and mean nothing to those that do not ask. There is no setting in the configuration file.
- `wink api` never asks: it has no mark. Its README line says so.

## The line in the transcript
(Our call) After a command other than `GET` got its answer, one line goes to standard error: the method, the path with the values in it, the status and the account (the id, and the name when it was given as one). An answer of 4xx or 5xx is an error, which says what happened, and then there is no line. Generated commands send one request each. It is the same neutral line for a search that is a `POST` as for a delete, since the table does not say which `POST`s only read. It is not printed for a dry run, for `wink api`, or when the request failed (the error says what happened).

## The first list, and how it is settled
The builder writes both lists from the specs and resolves every hit of the check by reading the operation. The result is the first thing a maintainer reviews in the pull request, listed in its description, before the check is trusted.

## Same as `wink api`
The request bytes are still those of `wink api`. The commands differ in what is put around the request (asking, the line), as said above, and a test keeps the request equal.

## Acceptance
- A test runs every command of the table with `--dry-run`, logged out and logged in, with an account by id and by name: the fake server sees no request at all, the answer is the object above with the right method and path, and nothing in it is a token.
- Tests of each field of the object, of redaction, of `--paginate`, `--include` and the commands that refuse `--dry-run`.
- The asking matrix: terminal with y, yes, n, empty and end of input; no terminal; `--yes`; `WINK_ASSUME_YES` with true, false, 1, 0 and garbage; standard input taken by `--data -`. Nothing is sent without a yes.
- Generation tests: an entry that is gone, moved or redundant; a suspicious verb in neither list; the table has the mark on all `DELETE`s; golden files.
- The README: what to give an agent (`--dry-run`, `--yes`, `WINK_ASSUME_YES`), what asks, and that `wink api` does not.
- By hand, by a maintainer, against staging: a dry run, and `wink webhooks delete <id>` with a no and a yes.

## Left to the builder
How the client hands back the request (an error type or a field), the names of the fields beyond those above, the wording of the marker, the prompt and the line, how the redaction of `--debug` is reused, how `--dry-run` and `--yes` are declared and refused where they mean nothing, and the format of `destructive.yaml`.
