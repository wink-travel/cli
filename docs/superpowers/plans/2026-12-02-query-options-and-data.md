# Query Options and `--data` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every query parameter of the specs is a checked option of its command, and every operation with a JSON body takes `--data`, so that only the 10 uploads still refuse.

**Architecture:** The table of #13 gains the query parameters (kind, required, allowed values) and a three-valued body. The generator reads them from the specs and fails on what it cannot represent. The builder in `internal/cmd` turns them into options and `--data`, checks them before sending, and sends through the same code as `wink api`.

**Tech Stack:** Go 1.26, cobra and pflag, `encoding/json`, `time`. No new dependencies.

**Spec:** docs/superpowers/specs/2026-12-02-query-options-and-data-design.md (builds on 2026-11-30-command-generator-design.md)

## Global Constraints

- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer. A usage mistake is `clierr.Usagef` (exit 2). Messages never quote a body or a value.
- `specs/` and `internal/cmd/generated/` are never edited by hand: run `make generate`.
- `make ci` must pass. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.
- Anti-goals: a request sent with a value the spec does not allow, or without something it requires; a generated command that sends something other than `wink api` sends for the same request; a body or value quoted in an error; a request sent with a body that is not JSON.
- `internal/generate` must not import `internal/cmd`.
- Commits are signed Conventional Commits ending `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`.
- Go needs `export GOPATH="$HOME/go"` in this environment.

## Review Focus

1. A query value with `&`, `=`, `#`, `%`, `+`, a space or a non-ASCII letter reaches the server as one value of its parameter and splits nothing. (Task 2)
2. A `--data` body that is invalid, or a path that cannot be read, is refused without the body, or anything in it, in the message. (Task 3)
3. `--data -` with an account that has to be chosen from a list: no prompt, and an error that says what to do. `--data @-` is not the same as `--data -`. (Task 3)
4. `--state active` sends `ACTIVE`; `--state nonsense` lists the allowed values and sends nothing; a repeated list option sends repeated parameters; `--flag=false` sends `false`; an option not given is not sent, and no default is ever sent. (Task 2)
5. `--data` bytes go out as given: a file with a trailing newline, a list as the body, and an object with unusual spacing are not reformatted. `--data ''`, `--data @` and a directory are exit 2. (Task 3)

## File Structure

| File | Holds |
|---|---|
| `internal/operation/operation.go` | Modify: `Kind`, `Query`, `Body` |
| `internal/generate/query.go` | New: query parameters to `[]operation.Query`, option names |
| `internal/generate/read.go` | Modify: the schema of a parameter |
| `internal/generate/arguments.go` | Modify: `needs` reads the body kinds |
| `internal/generate/build.go` | Modify: clash checks for option names |
| `internal/generate/render.go` | Modify: write `Query` and `Body` |
| `internal/cmd/operation_options.go` | New: query options of a command |
| `internal/cmd/operation_data.go` | New: `--data` |
| `internal/cmd/operation_run.go`, `operations.go`, `operation_refuse.go` | Modify |
| `internal/cmd/api_request.go` | Modify: the account step shared with the generated commands |

---

### Task 1: The table carries query parameters and the body kind

**Files:**
- Modify: `internal/operation/operation.go`, `internal/generate/read.go`, `arguments.go`, `build.go`, `render.go`, `internal/cmd/operation_refuse.go`, `internal/cmd/operation_refuse_test.go`, `internal/cmd/operations_test.go`
- Create: `internal/generate/query.go`
- Modify: `internal/generate/testdata/widgets.json`, the golden files, `internal/generate/build_test.go`, `render_test.go`; create `query_test.go`
- Regenerate: `internal/cmd/generated/`

**Interfaces:**
- Produces (package `operation`):

```go
type Kind string
const (Text Kind = "text"; Integer Kind = "integer"; Boolean Kind = "boolean"; List Kind = "list"; Date Kind = "date"; DateTime Kind = "date-time")

// Query is a query parameter, offered as the option --<Label>.
type Query struct {
	Name, Label string
	Kind        Kind
	Required    bool
	Values      []string // the allowed values, in the spec's spelling; empty when any is allowed
}

type Body int // what the operation takes as a JSON body
const (NoBody Body = iota; OptionalBody; RequiredBody)
```

  `Operation.Query` is `[]Query` (was `[]string`) and `Operation.Body` is `Body` (was `bool`). `Upload bool` stays: it marks a multipart body, and then `Body` is `NoBody`.
- Produces (package `generate`): `func queryOptions(raw rawOperation, taken []string) ([]operation.Query, error)` — `taken` are the labels the operation's path arguments already use.

Rules, all in the generator:
- A parameter's `schema` gives its kind: `string` is `Text`, or `Date` for format `date` and `DateTime` for `date-time`; `integer` is `Integer`; `boolean` is `Boolean`; `array` of `string` with no `enum` is `List`. `enum` on a string gives `Values`. Anything else fails, naming the operation and the parameter: another type, an array of another type or one with an `enum`, an `enum` on another type, an enum value that is not text, two values that differ only by case. Formats such as `uuid` and `int32`, defaults, minimum and maximum are read over.
- The option name is `kebab(name)` in full. The name must match `^_?[A-Za-z][A-Za-z0-9]*$`. Generation fails when a label is empty, in `reservedFlags` or `data`, in `taken`, or used twice in the operation.
- A body is read from `content`: only `application/json` and `multipart/form-data` are known, anything else fails, and both at once fails. JSON gives `OptionalBody` or `RequiredBody` by `required`; multipart sets `Upload`.
- `unsupported(o)` of `operation_refuse.go` keeps its behaviour of #13: `o.Body == operation.RequiredBody || o.Upload` or any `Query` with `Required`. `apiPath` writes the required queries only.

- [ ] **Step 1: Write the failing tests.**
  - Extend `testdata/widgets.json`: `search-widgets` takes `q` (required, text), `size` (integer), `active` (boolean), `tags` (array of string), `from` (string, format `date`), `until` (string, `date-time`), `state` (string, enum `["OPEN","CLOSED"]`) and `ref` (string, format `uuid`); give `create-widget` an optional body in a second operation `import-widgets` (`POST …/widget/import`) next to the required one. `fixtureOperations()` and the golden files follow.
  - `TestBuildFixture` compares the new entries, `Query` and `Body` included.
  - `TestQueryRefuses` (`query_test.go`): a table of parameters that must fail, each asserting the operationId and parameter in the error: `number`, `object`, an array of integers, an array with an enum, an enum on an integer, an enum with a number in it, enum values `A` and `a`, a name `a.b`, `a[b]`, `1a`, a label `env`, `data`, `help`, the label of a path argument, two parameters with one label (`fooId` and `foo-id`), and bodies of type `application/xml` and json plus multipart together. `TestQueryKinds`: `_gl` becomes label `gl`; `hotelIdentifier` becomes `hotel-identifier`; a `uuid` is `Text`.
  - `TestBuildCommittedSpecs` still passes with the committed specs; add: the sum of options is 102, of operations with a body 290 (`Body != NoBody`), and `Upload` 10.
- [ ] **Step 2: Run** `go test ./internal/generate/` — Expected: build failure.
- [ ] **Step 3: Implement** the types, `read.go` (`parameter` gains `Schema`), `query.go`, `needs` in `arguments.go` (calls `queryOptions` and reads the body), the clash check in `build.go`, `render.go` (`Query: []operation.Query{{Name: …, Label: …, Kind: operation.Text, Required: true, Values: []string{…}}}`, `Body: operation.RequiredBody`), and adapt `operation_refuse.go` and the `cmd` tests that build a hand table (`search.Query = []operation.Query{…}`, `create.Body = operation.RequiredBody`).
- [ ] **Step 4: Run** `go test ./internal/generate/ -run Golden -update`, read the golden files once, then `make generate`, `go build ./...`, `go test ./internal/generate/... ./internal/cmd/...` — Expected: PASS, and `TestCommittedTable` agrees. `wc -l internal/cmd/generated/*.go | sort -n | tail -2` shows files under 400 lines.
- [ ] **Step 5: Commit** `feat: describe query parameters and bodies in the table (#14)`

### Task 2: Query options

**Files:**
- Create: `internal/cmd/operation_options.go`
- Modify: `internal/cmd/operations.go`, `operation_run.go`, `operation_refuse.go`
- Test: `internal/cmd/operation_options_test.go`

**Interfaces:**
- Consumes: Task 1.
- Produces:

```go
func addQueryOptions(command *cobra.Command, queries []operation.Query)
func queryValues(cmd *cobra.Command, queries []operation.Query) (url.Values, error)
```

Rules:
- Each `Query` is a flag `--<Label>`: `Text`, `Integer`, `Date` and `DateTime` a string flag, `Boolean` a bool flag, `List` a repeatable string flag. A required one is marked required. The usage text says the kind, `(required)` and the allowed values.
- `queryValues` reads only flags that were given (`Changed`), so nothing optional, and no default, is sent. A value that is empty (also in a list) is `--x is empty: give it a value, or leave it out`. `Integer`: `strconv.ParseInt`, sent as `FormatInt`. `Date`: `time.Parse("2006-01-02")`, `DateTime`: `time.RFC3339`, both sent as typed. A `Boolean` is sent as `true` or `false`. With `Values`, the value is matched with `strings.EqualFold` and the spec's spelling is sent; otherwise exit 2 listing the allowed values. A message names the option and the kind, never the value.
- `runOperation` calls `queryValues` before anything else is looked up, and puts the result in `api.Request.Query`. `unsupported` and the refusal lose the query part: queries no longer refuse.

- [ ] **Step 1: Write the failing tests** against `newEcho` and a hand table with one option of each kind:
  - `TestQueryOptionsSend`: one value of each kind reaches the server as the right parameter; the same request through `wink api '<path>?…'` is the same (`Method`, `Path`, `Query`, `Auth`, `Accept`).
  - `TestQueryValuesAreOne` (Review Focus 1): values `a&b=c`, `x#y`, `50%`, `a+b`, `a b`, `é`, `a;b` arrive as exactly that value of that parameter and no other parameter appears.
  - `TestQueryEnum` (Focus 4): `--state open` sends `OPEN`; `--state nope` is exit 2 naming `OPEN` and `CLOSED`, nothing sent.
  - `TestQueryList`: `--tags a --tags b` sends `tags=a&tags=b`; a required list needs one.
  - `TestQueryBoolean`: not given sends nothing; `--active` sends `true`; `--active=false` sends `false`; a required one counts `=false` as given.
  - `TestQueryRefuses`: required missing; empty (`--q=`); `--size 1.5`; `--from 2026-13-01`; `--until 2026-01-01` (no time); a repeated empty list value: all exit 2, nothing sent, and the stderr never holds the value typed (use a recognisable fake such as `zz-not-a-secret`).
  - `TestQueryNeverDefault`: an operation with no option given sends no query at all.
  - `TestQueryHelp`: `--help` lists each option with its kind, `(required)` and the allowed values, and the example holds the required ones as `--q <q>`.
- [ ] **Step 2: Run** `go test ./internal/cmd/ -run Query` — Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./internal/cmd/` — Expected: PASS, the existing refusal tests adjusted: a query-only operation no longer refuses.
- [ ] **Step 5: Commit** `feat: take the query parameters as options (#14)`

### Task 3: `--data`

**Files:**
- Create: `internal/cmd/operation_data.go`
- Modify: `internal/cmd/api_request.go`, `operations.go`, `operation_run.go`, `operation_refuse.go`
- Test: `internal/cmd/operation_data_test.go`

**Interfaces:**
- Consumes: Task 2, the `stdin` type of `api_request.go`.
- Produces:

```go
func addDataOption(command *cobra.Command, body operation.Body)
func (s *session) readData(cmd *cobra.Command, in *stdin, body operation.Body) (data []byte, given bool, err error)
// accountIDFor is placeholderID with the rule that standard input, once read, leaves nobody to ask.
func (s *session) accountIDFor(cmd *cobra.Command, client account.Doer, settings config.Settings, header http.Header, usedStdin bool) (string, error)
```

Rules:
- `--data` exists when `Body != NoBody`; required when `RequiredBody`.
- A value is read as: `-` standard input through `in.read("-")`; a value starting with `@` is a file, `in.read(name)` with the rest (`@-` is refused, with a message that says to write `--data -`); anything else is the body. A `--data` given with an empty value, an empty file or an empty standard input is exit 2.
- The body must satisfy `json.Valid`; it is sent as read, with no change. The message is `--data is not valid JSON`, without the text.
- `accountIDFor` is what `prepareCall` does now with `asking.streams.InTTY = InTTY && !usedStdin`; `prepareCall` and `runOperation` both call it. `runOperation` passes `in.used`.
- `unsupported` is now `o.Upload`; `lacking` says `an upload` only; `apiCall` loses its body and query parts that no longer apply (an upload keeps `-X`, the multipart header and `--input form.txt`).
- `api.Request.Body` is the bytes; the HTTP layer sets the content type.

- [ ] **Step 1: Write the failing tests:**
  - `TestDataSources`: inline, `@file` and `-` each send the same bytes; the server sees them unchanged, also a file with a trailing newline, a list `[1,2]`, and `{ "a" : 1 }` (Focus 5). The request equals `wink api -X <method> <path> --input <file>`.
  - `TestDataRefuses`: `''`, `@`, `@-`, a missing file, a directory, an empty file, empty stdin, `{`, `{} {}`, `{}x`, a body with a byte order mark: exit 2, nothing sent, and stderr holds neither the typed text nor a fake secret inside it (Focus 2).
  - `TestDataRequired`: a required body without `--data` is exit 2 naming `--data`; an optional one sends no body and no content type; a command with no body has no `--data` (exit 2, unknown flag).
  - `TestDataStdin` (Focus 3): with `--data -`, an account that has several matches and a terminal on standard error: no prompt and exit 2 saying to give the account id; with `--account <id>` it works; `--data @-` is refused.
  - `TestUploadsStillRefuse`: an upload exits 2 with the `wink api` call, mentioning uploads only.
  - `TestAccountIDFor` through `wink api` and a generated command: both ask for a choice on a terminal and neither when standard input was read.
- [ ] **Step 2: Run** `go test ./internal/cmd/ -run "Data|Upload|AccountIDFor"` — Expected: FAIL.
- [ ] **Step 3: Implement**, extracting `accountIDFor` first (behaviour of `wink api` unchanged: run `go test ./internal/cmd/` after the extraction).
- [ ] **Step 4: Run** `go test ./internal/cmd/` — Expected: PASS.
- [ ] **Step 5: Commit** `feat: take a request body with --data (#14)`

### Task 4: The whole table, the README and the check

**Files:**
- Modify: `internal/cmd/operation_refuse_test.go` (`TestNothingRequiredIsLeftOut`), `README.md`, `CONTRIBUTING.md` only if it names the refusals
- Test: `internal/cmd/operations_table_test.go`

- [ ] **Step 1: Write the failing test** `TestEveryOperationRuns` over `generated.Operations()`: run each command with an id for each argument and flag, `--account` when it takes the account, each required option with a valid value (the first allowed value, `1`, `2026-01-02`, `2026-01-02T03:04:05Z`, `true`, `x`), and `--data '{}'` for a required body. Every command sends exactly one request with its method and no `{` in the path, except uploads (exit 2, nothing sent) and `/api/managing-entity/list`, which the fake answers itself. Also: the number of refused commands is the number of operations with `Upload`.
Also `TestAccountQueryOption`: `settings managing-entity is-name-unique --name x --managing-entity-identifier <id>` sends that id in the query and nothing from the selected account, and with `--account` it is exit 2 ("takes no account").
- [ ] **Step 2: Run** it — Expected: the old `TestNothingRequiredIsLeftOut` is replaced by it; FAIL until the previous tasks are in, then PASS.
- [ ] **Step 3: README.** In "Resource commands": query options (kinds, required, allowed values, `--flag=false`), `--data` (the three forms, one JSON value, sent as given), uploads as the only thing still refused with their `wink api` call, **nothing asks for confirmation and about 260 more commands that change data now run at once (#17)**, and the three commands that need one of two optional parameters: they work with `--url-name` or `--hotel-identifier` and the platform answers 400 when neither is given. Remove the "Not usable yet" bullets and the line about those three commands that sent readers to `wink api`.
- [ ] **Step 4: Run** `make ci` — Expected: PASS, every package at 80% or more.
- [ ] **Step 5: Try** `make build`, then `./bin/wink extranet rate-plan create --help`, `./bin/wink webhooks create` (exit 2, `--data` required), `./bin/wink webhooks create --data '{'` (exit 2), `./bin/wink booking-engine inventory show-lookup --help` — Expected: the options, the allowed values and the example appear. No command that would reach a wink.travel server.
- [ ] **Step 6: Commit** `docs: describe query options and --data (#14)`

The staging check (`wink webhooks list`) of #13 and a first `wink webhooks create --data …` against staging are the maintainer's: they go into the PR's test plan, unticked.
