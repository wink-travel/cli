# Safe Mutations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `--dry-run` shows a request and sends nothing; destructive commands ask first or refuse without `--yes`; every change leaves a line in the transcript.

**Architecture:** The HTTP client (`internal/api`) gets a dry-run mode in which `Do` returns the would-be request as an error, so nothing is ever sent. The generator marks destructive operations in the table from a reviewed list, and the command builder in `internal/cmd` asks, shows the dry run and prints the line.

**Tech Stack:** Go 1.26, cobra and pflag, `go.yaml.in/yaml/v3`. No new dependencies.

**Spec:** docs/superpowers/specs/2026-12-02-safe-mutations-design.md

## Global Constraints

- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer, except what the spec says. A usage mistake is `clierr.Usagef` (exit 2). Messages never quote a body or a value.
- `specs/` and `internal/cmd/generated/` are never edited by hand: run `make generate`.
- `make ci` must pass. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.
- Anti-goals: a dry run that sends anything (a lookup or a refresh of the login included); a destructive command sent without a yes; a yes that is not `--yes` or `WINK_ASSUME_YES` (a missing terminal is never a yes); a new destructive operation that gets into the specs unnoticed; a secret in what is shown.
- `internal/generate` must not import `internal/cmd`.
- Commits are signed Conventional Commits ending `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Go needs `export GOPATH="$HOME/go"` here.

## Review Focus

1. A dry run of any command, logged in or out, never causes a request or consults the login: the fake server sees none, and a token source that fails the test when asked is never asked. (Tasks 1 and 3)
2. Nothing secret is in a dry run's output: a caller's own `Authorization`, cookies, headers and query parameters named like a key or token are blanked. (Task 1)
3. A destructive command is never sent without a yes: not when standard input was taken by `--data -`, not with `WINK_ASSUME_YES` of `0`, empty or garbage, not on end of input, and a bad variable fails before anything is sent. (Task 4)
4. A new operation with a destructive-sounding verb stops generation until somebody decides. (Task 2)
5. The dry-run object goes to standard output in every output format and `--jq` works on it; the transcript line and the prompt go to standard error only. (Tasks 3 and 4)

## File Structure

| File | Holds |
|---|---|
| `internal/api/dryrun.go` | New: `WouldSend` and its building |
| `internal/api/client.go` | Modify: `Options.DryRun`, `Do`, `prepare` |
| `internal/generate/marks.go`, `destructive.yaml` | New: the two lists, their checks |
| `internal/generate/build.go`, `render.go`, `generate.go` | Modify |
| `internal/operation/operation.go` | Modify: `Destructive` |
| `internal/cmd/dryrun.go` | New: the option and the object |
| `internal/cmd/confirm.go` | New: `--yes`, the variable, the prompt |
| `internal/cmd/operation_run.go`, `api.go`, `api_request.go`, `platform.go`, `root.go` | Modify |

---

### Task 1: The client does not send in a dry run

**Files:**
- Create: `internal/api/dryrun.go`
- Modify: `internal/api/client.go`
- Test: `internal/api/dryrun_test.go`

**Interfaces:**
- Produces:

```go
// Options.DryRun: with it, Do sends nothing and never asks Tokens for a token.
// WouldSend is the error Do returns in a dry run, instead of sending.
type WouldSend struct {
	Method string
	URL    string      // the whole URL; values of query parameters named like a secret are blanked
	Header http.Header // as a real request has it; secret values are "[redacted]"
	Body   []byte      // as given
}
func (*WouldSend) Error() string // "dry run: nothing was sent"
```

Rules: `Do` still runs everything before the token step and fails on what it fails on (method, headers, URL). The request holds the default headers (`Accept`, `Wink-Version`, `User-Agent`, `Content-Type` when there is a body). Where the login's token would go (not the sign-in host, no caller `Authorization`), `Authorization` is `Bearer [redacted]`. A caller's own `Authorization`, cookies and any header or query parameter for which `secretName` says so are blanked, using the existing redactor. `--debug` still prints its trace for nothing, since nothing is sent.

- [ ] **Step 1: Write the failing tests** with an `httptest` server that fails on any request and a `TokenSource` that fails the test when called: `TestDryRunSendsNothing` for GET, POST with a body, PUT, PATCH and DELETE (the server and the source untouched, `errors.As` finds `*WouldSend`, method, URL with query and body are as asked); `TestDryRunHeaders` (defaults present, `Content-Type` only with a body, `Authorization: Bearer [redacted]`, no `Authorization` for the sign-in host); `TestDryRunBlanksSecrets` (a caller `Authorization: Bearer fake-own-token-7777`, `Cookie`, `X-Api-Key`, `?token=fake-query-secret`: none of the values appears anywhere in the struct, `Error()` included); `TestDryRunStillRefuses` (a bad method, a path with `..`, a header with a control character fail as before, and not with `WouldSend`); `TestNotDryRun` (the default sends).
- [ ] **Step 2: Run** `go test ./internal/api/ -run DryRun` — Expected: build failure.
- [ ] **Step 3: Implement.** In `prepare`, skip the token step when `DryRun` is set and put the placeholder; in `Do`, return `&WouldSend{…}` right after `prepare` when `DryRun` is set. Build `Header` and `URL` through the call's redactor and `secretName`.
- [ ] **Step 4: Run** `go test ./internal/api/` — Expected: PASS.
- [ ] **Step 5: Commit** `feat: let the client show a request instead of sending it (#17)`

### Task 2: The table marks destructive operations

**Files:**
- Create: `internal/generate/marks.go`, `internal/generate/destructive.yaml`
- Modify: `internal/operation/operation.go`, `internal/generate/build.go`, `render.go`, `generate.go`, the tests that call `Build`
- Test: `internal/generate/marks_test.go`; golden files
- Regenerate: `internal/cmd/generated/`

**Interfaces:**
- Produces: `Operation.Destructive bool`;

```go
// Marks are the two lists of destructive.yaml.
type Marks struct {
	Destructive []Mark // operations other than DELETE that ask first
	Reviewed    []Mark // looked at, and not destructive
}
type Mark struct{ Group, OperationID, Method, Path string } // yaml keys: group, operationId, method, path
func parseMarks(body []byte) (Marks, error) // unknown keys are errors; `//go:embed destructive.yaml` as committedMarks
// As built: Build keeps its signature and calls BuildWith, which takes the marks.
func BuildWith(specs map[string][]byte, overrides []Override, marks Marks) ([]operation.Operation, error)
```

`destructive.yaml` has the keys `destructive:` and `reviewed:`, each a list of entries.

Rules, collected as errors naming the operation, like the overrides:
- Every `DELETE` is `Destructive`. An entry of `destructive` or `reviewed` fails when its operation is gone or has another method or path, when it is a `DELETE`, and when it is in both lists. An entry of `destructive` marks its operation.
- A non-`DELETE` operation in neither list fails when a word of its verb is one of `cancel refund revoke rotate withdraw withdrawal purge reset disable reject remove delete replace redeliver expire void terminate`.

- [ ] **Step 1: Write the failing tests:** `TestMarksDeleteIsDestructive`; `TestMarksListed` (a listed PATCH is marked, an unlisted one is not); `TestMarksFail` (a table: entry gone, method moved, path moved, a `DELETE` listed, in both lists, a PATCH with verb `cancel-x`, `refund`, `rotate-secret`, `redeliver-dead`, `replace-things` in neither list, each asserting the operationId); `TestMarksReviewedPasses`; render golden with a destructive entry; `TestBuildCommittedSpecs` builds with the committed marks and asserts every `DELETE` is marked and every other marked one is in `destructive.yaml`, logging the count (about 70).
- [ ] **Step 2: Run** `go test ./internal/generate/` — Expected: build failure.
- [ ] **Step 3: Implement**, and pass `Marks{}` in the tests that call `Build` for something else.
- [ ] **Step 4: Write the first lists.** Run generation with empty lists, and for each non-`DELETE` operation it names read its spec and decide. Start the `destructive` list from the design (`cancel-hotel-booking`; the `cancel`, `cancel-group-booking`, `request-refund`, `immediate-refund` and `immediate-group-refund` of the user and travel-agent bookings; `rotate-secret`; webhook delivery `cancel` and `redeliver-dead`; the two `replace-…-sales-channels`; `payment` withdrawal `initiate`; `bank-account` `add` and `upsert`; the `revolut` `add-payout-account` and `upsert-payout-account`; `accept-invite`; `update-owner` and `update-status` of a managing entity; `remove-managed-social-settings-connection`) and the `reviewed` list from the rest (for example the `resend-confirmation-email`s, `redeliver`, `send-test-event`). Copy the final lists, with one line of reason for each `reviewed` entry, into the commit message body so that the maintainer can review them.
- [ ] **Step 5: Run** `make generate && go build ./... && go test ./internal/generate/... ./internal/cmd/...` — Expected: PASS; `wc -l internal/cmd/generated/*.go` all under 400.
- [ ] **Step 6: Commit** `feat: mark the destructive operations in the table (#17)`

### Task 3: `--dry-run`

**Files:**
- Create: `internal/cmd/dryrun.go`
- Modify: `internal/cmd/platform.go` (`apiOptions` reads the option), `operations.go`, `operation_run.go`, `api.go`, `api_request.go`
- Test: `internal/cmd/dryrun_test.go`

**Interfaces:**
- Consumes: Task 1, Task 2.
- Produces:

```go
func addDryRunOption(command *cobra.Command)                      // --dry-run on a command: generated commands and wink api only
func dryRunOn(cmd *cobra.Command) bool
const dryAccountMarker = "ACCOUNT-ID"
// callMeta says what a render needs to know of a call beyond the request.
type callMeta struct{ account string; named bool; destructive *bool }
func (s *session) showDryRun(cmd *cobra.Command, would *api.WouldSend, meta callMeta) error
```

`preparedCall` gains a `meta callMeta`. The object is `{dryRun: true, method, url, headers (map of lists), body (the JSON value, or null), destructive (generated commands only), account (omitted when the call has none: {id} for an id, {asked, lookedUp: false} for a name), note (when --paginate)}`, written to standard output through the usual output options like any answer, exit 0.

Rules: `apiOptions` sets `api.Options.DryRun` from the option. `sendAndShow` and `callAPI` turn a `*api.WouldSend` from `Do` (also when `paginate` wraps it) into `showDryRun`. `accountIDFor` turns a `*api.WouldSend` from the lookup of a name into `dryAccountMarker` and no error; the shown URL has `ACCOUNT-ID`. `--include` with `--dry-run` is exit 2. `--dry-run` is declared only on generated commands and `wink api`: others refuse it as any unknown option (exit 2).

- [ ] **Step 1: Write the failing tests:**
  - `TestDryRunEveryCommand`: over `generated.Operations()`, logged out and logged in, with the account as an id and as a name (`--account fake-one` against the `accounts` fake): exit 0, the fake saw no request at all, the object has the command's method and a path without `{`, and no token (Focus 1).
  - `TestDryRunObject`: each field for a GET, a POST with `--data`, a destructive DELETE (`destructive: true`) and `wink api` (no `destructive`); `-o yaml`, `--jq .method`.
  - `TestDryRunAccountByName`: the URL holds `ACCOUNT-ID`, `account` is `{asked, lookedUp: false}`; with an id it is in the URL and `account` is `{id}`; with no account, exit 2.
  - `TestDryRunBlanksSecrets`: `wink api … -H 'Authorization: Bearer fake-own-token-7777' -H 'Cookie: s=fake-cookie-value'`: neither value in stdout or stderr.
  - `TestDryRunPaginate` (one request shown, `note` set), `TestDryRunRefusals` (`--include` exit 2; `wink account list --dry-run`, `wink auth status --dry-run`, `wink version --dry-run` exit 2), `TestDryRunChecksFirst` (a bad `--data` or a missing required option is still exit 2).
  - `TestDryRunMatchesARealRun`: the method, path, query, body and non-token headers of the object equal what the fake receives from the same command without `--dry-run`.
- [ ] **Step 2: Run** `go test ./internal/cmd/ -run DryRun` — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./internal/cmd/` — Expected: PASS.
- [ ] **Step 5: Commit** `feat: add --dry-run (#17)`

### Task 4: Asking, `--yes` and the line in the transcript

**Files:**
- Create: `internal/cmd/confirm.go`
- Modify: `internal/cmd/root.go` (`--yes`), `operation_run.go`, `api.go` (`sendAndShow` returns the status)
- Test: `internal/cmd/confirm_test.go`

**Interfaces:**
- Consumes: Tasks 2 and 3.
- Produces:

```go
// confirmed asks, where a destructive command has to be said yes to: --yes or WINK_ASSUME_YES, else a
// person on a terminal, else exit 2. A no is exit 1 ("Cancelled").
func (s *session) confirmed(cmd *cobra.Command, in *stdin, what string) error
func (s *session) sendAndShow(cmd *cobra.Command, call preparedCall, include bool) (status int, err error)
```

Rules: `--yes` is a persistent option of the root and means nothing to commands that do not ask. `WINK_ASSUME_YES` is read with `strconv.ParseBool` and only when the command is destructive and not a dry run; any other value is exit 2, before anything is sent. In `runOperation`, after the path is built and before sending, a `Destructive` operation that is not a dry run calls `confirmed`. A terminal is standard input and standard error both, and standard input not taken by `--data -`. The prompt goes to standard error: the command, the method and path with the values, and the account (the id it resolved to, and the name when given as one), then `Continue? [y/N]`; only `y` and `yes` in any case are yes, and an empty line or the end of input is no. Without a terminal the error says to pass `--yes` or to set `WINK_ASSUME_YES`. After a non-`GET` generated command got a 2xx answer, one line goes to standard error: the method, the path with the values, the status and the account (id, and name when given as one). `wink api` never asks and prints no line; a dry run prints none.

- [ ] **Step 1: Write the failing tests** (a hand table with a destructive DELETE and PATCH, a plain PATCH and a read POST, against `newEcho`):
  - `TestConfirmMatrix`: a terminal with `y`, `YES`, `n`, empty, end of input and `yess`; no terminal; `--yes`; `WINK_ASSUME_YES` of `true`, `1`, `false`, `0`, empty, `maybe`; `--yes` with `WINK_ASSUME_YES=maybe`; standard input taken by `--data -` on a terminal. For each: the exit code, and whether the server saw a request. Nothing is sent without a yes (Focus 3).
  - `TestConfirmPrompt`: the prompt goes to stderr, names the method, path and the account id, and the name when it was a name; stdout holds nothing.
  - `TestNoAskingElsewhere`: a non-destructive command, `wink api -X DELETE`, and a dry run of a destructive one never ask and never read a bad `WINK_ASSUME_YES`.
  - `TestTranscriptLine`: after a PATCH, the line on stderr only; none for a GET, a 4xx answer, `wink api`, a dry run; a read POST gets the neutral line (Focus 5).
  - `TestConfirmTable`: over `generated.Operations()` with no terminal and no yes, every `Destructive` command exits 2 with nothing sent, and every other one sends.
- [ ] **Step 2: Run** `go test ./internal/cmd/ -run "Confirm|Transcript|NoAsking"` — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./internal/cmd/` — Expected: PASS, the earlier tests adjusted where they ran a destructive command: they pass `--yes`.
- [ ] **Step 5: Commit** `feat: ask before a destructive command (#17)`

### Task 5: Documentation and the whole check

**Files:** Modify `README.md`, `CONTRIBUTING.md` (the list, and what a spec update asks of a reviewer).

- [ ] **Step 1: README.** A section "Safe changes": `--dry-run` and what the object holds (and that its body is shown as given, so keep it out of logs when it holds secrets), what asks (about 70 commands, the list is `internal/generate/destructive.yaml`), `--yes`, `WINK_ASSUME_YES`, that no terminal is never a yes, the line on stderr, and that `wink api` neither asks nor prints it. Replace "Nothing asks for confirmation" in each place; keep that `wink api` and the other commands that change data without a mark run at once. For agents: use `--dry-run` first, pass `--yes` only deliberately.
- [ ] **Step 2: CONTRIBUTING.** After `make specs`, `make generate` may stop on a new destructive-sounding operation: decide in `destructive.yaml`, and say in the pull request which list it went into.
- [ ] **Step 3: Run** `make ci` — Expected: PASS.
- [ ] **Step 4: Try** `make build`, then `./bin/wink webhooks delete <id> --dry-run` (logged out), `./bin/wink webhooks delete <id>` without a terminal (exit 2), `./bin/wink webhooks list --dry-run -o yaml`, `./bin/wink account list --dry-run` (exit 2) — Expected as described. No real server is reached.
- [ ] **Step 5: Commit** `docs: describe --dry-run and confirmation (#17)`

The by-hand checks of the design (a dry run against staging, and `wink webhooks delete <id>` with a no and a yes) belong in the PR's test plan, unticked.
