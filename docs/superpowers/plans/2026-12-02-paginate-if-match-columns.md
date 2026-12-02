# `--paginate`, `--if-match` and default columns Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Generated commands get `--paginate` (on page answers), `--if-match` (on operations that declare the header), and default table columns written by the generator, with a table that shows the rows of a page.

**Architecture:** The table (`internal/operation`) gains `Paged`, `IfMatch` and `Columns`; the generator reads them from the specs (the response schemas need `$ref` resolution, new); the one command builder in `internal/cmd` turns them into options and into the shape of the answer shown. `internal/paginate` and `internal/output` are reused, `output` gaining default columns.

**Tech Stack:** Go 1.26, cobra/pflag, encoding/json. Run Go as `export PATH=/opt/homebrew/bin:$PATH GOPATH=$HOME/go` then `make ci` (not `/usr/local/go`).

**Spec:** docs/superpowers/specs/2026-12-02-paginate-if-match-columns-design.md

## Global Constraints

- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer. A usage mistake is exit 2 and never quotes a value that was given.
- `specs/` and `internal/cmd/generated/` are never edited by hand: `make generate`, and the drift test `TestCommittedTable` must pass.
- Coverage at least 80% per package; files under 400 lines, generated ones too (the renderer splits them); functions under 50 lines.
- Commits: conventional, lowercase, ending with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Builds on Bamboo only; never merge into master directly.

## Review Focus

- A table asked of a page whose `content` is null, missing or not a list, or of an answer that is not JSON: shown as it is, never a panic or an empty table.
- `--paginate` on a POST search whose `--data` has no `page`/`size` or `skip`/`take`, or none at all: exit 2 with the message of `wink api`, nothing sent.
- `--if-match` empty or with a control character: exit 2 naming the option and not the value; with `--dry-run` the header is shown.
- A default column that no row has is skipped; when none of them is in any row the table behaves as today; `--columns` naming a missing column is still exit 2.
- A spec whose response `$ref` is missing or loops: generation fails naming the operation, and never quietly leaves it without columns.
- The page footer goes to standard error, never to standard output, and not for a merged `--paginate` answer.

## Rulings carried by this plan

- Ruling: the format is still chosen as today (JSON unless `-o table` or `--columns`, also on a terminal, because tables suit nested answers poorly). The design's "also when the table is chosen because the output is a terminal" is then vacuous: the defaults apply whenever a table is shown. Cost if wrong: a list on a terminal is JSON until `-o table`; making it a table by default is one line in `rendered`.

## File Structure

| File | Responsibility |
|---|---|
| `internal/operation/operation.go` | `Paged`, `IfMatch`, `Columns` of an operation |
| `internal/generate/read.go`, `arguments.go` | read `If-Match` header parameters |
| `internal/generate/response.go` (new) | resolve the answer schema: paged, default columns, in document order |
| `internal/generate/render.go` | write the three fields |
| `internal/output/columns.go`, `output.go` | `Options.DefaultColumns` |
| `internal/cmd/operation_answer.go` (new) | the shape of an answer: page rows, columns, footer |
| `internal/cmd/operation_paginate.go` (new) | `--paginate` option and run |
| `internal/cmd/operation_ifmatch.go` (new) | `--if-match` option, check, 409/412 advice |

### Task 1: The table says what an operation accepts

**Files:** Modify `internal/operation/operation.go`, `internal/generate/read.go`, `internal/generate/arguments.go`, `internal/generate/query.go`, `internal/generate/render.go`; Test `internal/generate/ifmatch_test.go` (new), golden files.

**Interfaces:**
- Produces: `operation.Operation` fields `IfMatch bool`, `Paged bool`, `Columns []string` (the last two are filled in Task 2). `parameter.In == "header"` is read already.

- [ ] **Step 1: Write the failing tests** in `ifmatch_test.go`: `TestIfMatchRead` (an operation with an optional header parameter `If-Match`, any case, has `IfMatch` true; one without it, or with another optional header, false); `TestIfMatchNameIsTaken` (a query parameter called `ifMatch`, or a path parameter whose label is `if-match`, fails generation naming the operation and `--if-match`); `TestIfMatchRendered` (golden: `IfMatch: true,` written; the three fields left out when zero). A required `If-Match` header still fails as today (`needs`).
- [ ] **Step 2: Run them; expect FAIL** (`go test ./internal/generate/ -run IfMatch`; fields do not exist).
- [ ] **Step 3: Implement.** Add the three fields to `operation.Operation` with comments. In `needs`, set `o.IfMatch` when a parameter has `In == "header"` and `strings.EqualFold(Name, "If-Match")`. Add `"if-match"` and `"paginate"` to the extra reserved labels next to `"data", "dry-run"` in `queryOptions` and `labelled`. In `entryOf` write `IfMatch`, `Paged` with `flag(...)` and `Columns` as `[]string{...}` after `Query`.
- [ ] **Step 4: Run `go test ./internal/generate/`; expect PASS** (update golden files with the package's update flag if it has one, then read the diff).
- [ ] **Step 5: Commit** `feat: record in the table which operations take If-Match (#14)`.

### Task 2: The generator reads the answer's schema

**Files:** Create `internal/generate/response.go`; Modify `internal/generate/read.go` (rawOperation gets `Responses`; `readDocument` keeps `components.schemas`), `internal/generate/build.go` (`describe` calls `answerOf`); Test `internal/generate/response_test.go`; regenerate with `make generate`.

**Interfaces:**
- Consumes: Task 1 fields.
- Produces: `func answerOf(schemas map[string]json.RawMessage, raw rawOperation) (paged bool, columns []string, err error)`.

- [ ] **Step 1: Write the failing tests** in `response_test.go`: `TestAnswerPaged` (a 200 JSON response whose schema, directly or through `$ref` chains, is an object with an array `content` and integers `number`, `size`, `totalPages`, `totalElements` is paged; an array response and an object without those are not); `TestAnswerColumns` (items of the array, or of `content`: plain properties (string, integer, number, boolean, also through `$ref`) in the **order of the document**, `id` then `name` first when present, at most 8, objects and arrays left out; no plain property or no schema: none); `TestAnswerNoJSON` (no 200, a 204, or a non-JSON content type: no columns, not an error); `TestAnswerBrokenRef` and `TestAnswerLoop` (a `$ref` that is not in `components.schemas`, or loops, fails generation, the message naming the operation id and the ref); `TestCommittedCounts` (over the committed table: 29 operations are `Paged` and 124 are `IfMatch`, logged; every `Paged` one has `Columns`; a failing count tells to read the diff of the table and update the numbers on purpose).
- [ ] **Step 2: Run; expect FAIL.**
- [ ] **Step 3: Implement `answerOf`.** Property order needs a token decode (`json.Decoder`), since a Go map loses it: write a small `orderedProperties(raw) ([]property, error)`. Follow only `#/components/schemas/<name>`; a depth guard of 16 reports a loop. Only the `200` response of `application/json` is read. Wire it into `describe` after `needs`.
- [ ] **Step 4: Run `go test ./internal/generate/`, then `make generate`; expect PASS and read `git diff --stat` of `internal/cmd/generated`** (counts as in the test; drift test `TestCommittedTable` green; every generated file under 400 lines).
- [ ] **Step 5: Commit** `feat: record in the table which answers are pages, and their default columns (#14)`.

### Task 3: The table can have default columns

**Files:** Modify `internal/output/output.go` (`Options.DefaultColumns []string`), `internal/output/columns.go`; Test `internal/output/columns_test.go`.

**Interfaces:**
- Produces: `output.Options.DefaultColumns`. `Validate` must not treat it as `--columns` (it does not trip "--columns only works with -o table" and does not force the table format in `Resolve`).

- [ ] **Step 1: Write the failing tests:** `TestDefaultColumns` (a list of objects with defaults `["id","name","state"]`: those columns in that order; a default no row has is left out; none present: the columns of today; `Columns` given replaces the defaults, and a given column no row has is still the `unknown column` error); `TestDefaultColumnsOfAnObject` (a single object ignores them); `TestDefaultColumnsDoNotForceATable` (`Resolve` with only defaults and a non-terminal is JSON).
- [ ] **Step 2: Run; expect FAIL.**
- [ ] **Step 3: Implement** in `selectColumns`: when `requested` is empty and defaults exist, keep the defaults that some row has, in the defaults' order; if that leaves none, continue as today. Pass the defaults through `writeTable`/`grid`/`listGrid`.
- [ ] **Step 4: Run `go test ./internal/output/`; expect PASS.**
- [ ] **Step 5: Commit** `feat: let a table have default columns (#14)`.

### Task 4: `--paginate` and the rows of a page

**Files:** Create `internal/cmd/operation_answer.go`, `internal/cmd/operation_paginate.go`; Modify `internal/cmd/operations.go` (declare the option), `internal/cmd/operation_run.go`, `internal/cmd/api.go` (`sendAndShow`, `rendered` take an answer shape), `internal/cmd/api_request.go` (`preparedCall.shape`); Test `internal/cmd/operation_paginate_test.go`, `internal/cmd/operation_answer_test.go`, and the hand table `widgetTable()` gains a paged list, a paged search (POST) and an operation with `Columns`.

**Interfaces:**
- Consumes: Tasks 1–3 (`o.Paged`, `o.Columns`, `output.Options.DefaultColumns`); `paginate.All`, `paginate.Check`; `session.showAnswer`, `session.rendered`.
- Produces: `type answerShape struct { columns []string; paged, merged bool }` in `preparedCall`; `func addPaginateOption(command *cobra.Command, o operation.Operation)`; `func (s *session) showAnswerAs(cmd *cobra.Command, response *api.Response, shape answerShape) error` (`showAnswer` calls it with the zero shape).

- [ ] **Step 1: Write the failing tests.** `TestPaginateOption` (declared on the paged operations only; on another command `--paginate` is an unknown option, exit 2); `TestPaginateAllPages` (the fake serves 3 pages of a GET list: one merged answer with every item, the requests asked for pages 0, 1, 2, nothing else); `TestPaginateSearch` (a POST search with `--data '{"page":0,"size":2}'` is followed; with `--data '{}'` and with no `--data` it is exit 2 with nothing sent); `TestPaginateDryRun` (only the first request is shown, with the note of `wink api`); `TestTableShowsRowsOfAPage` (`-o table` of a page prints the rows of `content` with the operation's default columns and the footer `page 1 of 3, 5 items` on stderr only; `--columns` replaces the defaults; `-o json`, `--jq` and `-o yaml` show the whole page; a merged `--paginate` answer has all items and no footer); `TestTableOfOddPages` (`content` null, missing, not a list, and a non-JSON answer: shown as they are, exit 0).
- [ ] **Step 2: Run; expect FAIL.**
- [ ] **Step 3: Implement.** `addPaginateOption` declares `--paginate` (text of `wink api`) only when `o.Paged`. `runOperation` builds `answerShape{columns: o.Columns, paged: o.Paged}`; with `--paginate` it calls `paginate.Check` (exit 2 before any lookup beyond what is done for every command), then `everyPage` with `merged: true`, treating a dry run as `callAPI` does (note included). `rendered` sets `options.DefaultColumns` from the shape, and for a table of a paged answer replaces the body by its `content` when that is a list (footer on stderr when `totalPages > 1` and not merged).
- [ ] **Step 4: Run `go test ./internal/cmd/`; expect PASS.**
- [ ] **Step 5: Commit** `feat: add --paginate and show the rows of a page (#14)`.

### Task 5: `--if-match`

**Files:** Create `internal/cmd/operation_ifmatch.go`; Modify `internal/cmd/operations.go`, `internal/cmd/operation_run.go`; Test `internal/cmd/operation_ifmatch_test.go`.

**Interfaces:**
- Produces: `func addIfMatchOption(command *cobra.Command, o operation.Operation)`; `func ifMatchValue(cmd *cobra.Command) (string, bool, error)`; `func adviseOnConflict(call preparedCall, err error) error`.

- [ ] **Step 1: Write the failing tests.** `TestIfMatchOption` (declared on `IfMatch` operations only; other commands: unknown option, exit 2; never required); `TestIfMatchSent` (`--if-match '"3"'` reaches the fake as the header `If-Match: "3"` byte for byte; not given: no such header); `TestIfMatchRefused` (empty, and a value holding a newline or other control character: exit 2, stderr names `--if-match` and never holds the value, nothing sent); `TestIfMatchDryRun` (the header is in `headers` as given); `TestIfMatchConflictAdvice` (a 409 and a 412 answered to a request with the header keep the platform's title and detail and add one line that the record changed and should be read again; a 409 without the header, and a 404 with it, get nothing added).
- [ ] **Step 2: Run; expect FAIL.**
- [ ] **Step 3: Implement.** Option is a string `--if-match` ("only if the record still has this version: its `version` field, sent as If-Match"). Set `header.Set("If-Match", value)` in `operationCall` before the client is built; check emptiness and control characters (below 0x20 or 0x7f) first. `adviseOnConflict` copies a `*clierr.Error` with `Status` 409 or 412 and appends to `Detail`; call it where `runOperation` gets the error of `sendAndShow`.
- [ ] **Step 4: Run `go test ./internal/cmd/`; expect PASS.**
- [ ] **Step 5: Commit** `feat: add --if-match (#14)`.

### Task 6: Counts over the whole table, documentation, and the gate

**Files:** Modify `README.md`, `CONTRIBUTING.md` (a spec update that changes the counts or the columns shows in the diff of the table); Test `internal/cmd/operations_table_test.go`.

- [ ] **Step 1: Write the failing test** `TestPaginateAndIfMatchOverTheTable`: over `generated.Operations()`, a command has `--paginate` exactly when `Paged`, `--if-match` exactly when `IfMatch`; every command still sends one request (the existing whole-table test stays green); every `Paged` operation with `--paginate --dry-run` exits 0 and sends nothing.
- [ ] **Step 2: Run; expect FAIL or PASS as Tasks 4–5 left it; fix what it finds.**
- [ ] **Step 3: Document** `--paginate`, `--if-match` (with the 409/412 advice) and the default columns in the README section on generated commands; say that `wink api` has none.
- [ ] **Step 4: Run `make ci`; expect exit 0.**
- [ ] **Step 5: Commit** `docs: describe --paginate, --if-match and default columns (#14)`.
