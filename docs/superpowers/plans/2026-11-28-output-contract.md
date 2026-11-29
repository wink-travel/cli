# Output Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** Fixed output formats and exit codes for every `wink` command (#4).

**Architecture:** Commands return an `output.Result`; `output.Render` formats it. `cmd.Execute` is the single place that turns errors into stderr text and an exit code.

**Tech Stack:** Go 1.26, cobra, `github.com/itchyny/gojq@v0.12.20`, `go.yaml.in/yaml/v3@v3.0.6`, `golang.org/x/term` (v0.48.0, or the newest that keeps `go 1.26` in go.mod).

**Spec:** docs/superpowers/specs/2026-11-28-output-contract-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: no secrets.
- Formats: `json|yaml|table|text`. Exit codes 0-7 as in the spec.
- Coverage at least 80% in each new package. `make ci` green before review.
- Branch `feat/output-contract`; conventional commits, signed.

## Review Focus
1. Server strings with ANSI, newline or bidi characters in a table, `text`, an error line, or `--jq`/`--template` output on a terminal: stripped there, raw when piped (Tasks 3, 4).
2. A typed nil slice: JSON `[]`, not `null` (Task 2).
3. Integers above 2^53 and above int64 in every format, and numeric comparison in `--jq` and `--template` (Tasks 2, 4).
4. A flag error before `-o json` was parsed (`--nope -o json` on a terminal): still a JSON error (Task 5).
5. List items with differing or nested fields: columns are the union of scalar fields; nothing panics on a mixed list (Task 3).

---

### Task 1: Errors and exit codes
**Files:** Create `internal/clierr/clierr.go`, `clierr_test.go`.
**Produces:**
- `const OK, General, Usage, AuthRequired, Forbidden, NotFound, RateLimited, ServerError = 0..7`
- `type Error struct{ Code, Status int; Title, Detail string }`; `Error() string` returns Detail, else Title
- `Usagef(format string, a ...any) error`; `FromStatus(status int, title, detail string) *Error`; `CodeOf(err error) int` (nil 0, wrapped `*Error` its Code, other 1)
- `Codes() []struct{ Code int; Meaning string }` (drives the help topic)

- [ ] Test `TestFromStatusMapsToExitCode`: 400→2, 401→3, 403→4, 404→5, 422→2, 429→6, 500→7, 502→7, 503→7, 409→1, 418→1.
- [ ] Test `TestCodeOf`: nil, plain, `fmt.Errorf("x: %w", Usagef("y"))` → 0, 1, 2.
- [ ] Run `go test ./internal/clierr/` (fails), implement, run (passes).
- [ ] Commit `feat: add the exit-code contract`.

### Task 2: Options, data normalising, json and yaml
**Files:** Create `internal/output/{output.go,normalize.go,json.go,yaml.go}`, tests, `testdata/*.golden`.
**Produces:**
- `type Format string` (`JSON, YAML, Table, Text`)
- `type IO struct{ Out, Err io.Writer; TTY bool; Getenv func(string) string }`
- `type Options struct{ Format Format; JQ, Template string; Columns []string; NoColor bool }`
- `type Result struct{ Data any; Line string }` (`Line`, when set, is the `text` form)
- `Render(io IO, o Options, r Result) error`
- `Resolve(o Options, tty, isList bool) (Format, error)`

Rules: `Resolve` errors are `clierr.Usagef` and list the valid values. `--jq` allows format empty or `json`; `--template` needs format empty; `--columns` needs format empty or `table` (empty then means `table`); the three are mutually exclusive. Otherwise empty means `json` when not a TTY, else `table` for lists and, for single values, `text`. `Result.Line` set means a single value.
Normalising: marshal to JSON, decode with `UseNumber`; a nil slice becomes `[]`. JSON is indented two spaces, no HTML escaping, trailing newline. YAML emits numbers verbatim (build `yaml.Node` values; `json.Number` must not come out quoted).

- [ ] Test `TestResolve`: table covering every rule above, including invalid `-o xml`.
- [ ] Golden test `TestRenderGolden` for `json` and `yaml`, list and object, fixtures including `9007199254740993`, `18446744073709551616`, `1.50`, `"<a&b>"`.
- [ ] Test `TestNilSliceIsEmptyList`: `var s []item` renders `[]\n`.
- [ ] Fail, implement, pass. Commit `feat: render json and yaml output`.

### Task 3: table, text and colour
**Files:** Create `internal/output/{table.go,text.go,sanitize.go,color.go}`, tests, goldens.
**Consumes:** Task 2 types. **Produces:** `Sanitize(s string) string`; `colorEnabled(io IO, o Options) bool`.

Rules: columns are the union of scalar fields, `id` then `name` first, rest alphabetical; headers upper-case; `--columns` keeps the given order and may name nested fields (shown as compact JSON); an unknown column is a usage error listing the available ones. Empty list prints nothing. A list of scalars has one `VALUE` column. `table` of an object: `KEY  VALUE` rows. `text` of an object: `key<TAB>value` lines; of a list: one tab-separated line per item, no header; of a scalar: the value. `Sanitize` turns newline and tab into a space and drops other `unicode.IsControl` runes and U+202A-202E, U+2066-2069. Only the table header line is coloured (bold), wrapped after alignment. Precedence: `--no-color` > `NO_COLOR` non-empty > `CLICOLOR_FORCE` non-empty and not `0` > TTY.

- [ ] Golden tests for `table` and `text`, list and object.
- [ ] Tests `TestColumns` (order, nested, unknown, mixed and nested items, empty list), `TestSanitize` (`"a\x1b[31mb\nc\u202e"` → `"a[31mb c"`), `TestColorEnabled` (precedence table), `TestNoColorCodesInJSONWithForce`.
- [ ] Fail, implement, pass. Commit `feat: render table and text output`.

### Task 4: --jq and --template
**Files:** Create `internal/output/{jq.go,template.go}`, tests. Modify `go.mod`.
Rules: gojq without an environ loader; each result on its own line; strings raw, other values JSON (indented on TTY, compact when piped). Parse, compile and run errors are usage errors. Templates use `text/template` with `missingkey=error`, no added newline; integers are passed as `int64` when they fit, `*big.Int` text otherwise, decimals as `float64`; parse and execute errors are usage errors. On a TTY, string data is sanitised before either.

- [ ] Tests: `.[].id` on big IDs keeps digits; `.[] | select(.count > 1) | .name` prints unquoted; `env.HOME` and `$ENV.HOME` give `null`; `.[` and `error("x")` exit code 2; `{{range .}}{{if eq .count 2}}{{.name}}{{end}}{{end}}`; missing key → code 2; escape sequence stripped on TTY, kept when piped.
- [ ] Fail, implement, pass. Commit `feat: filter output with --jq and --template`.

### Task 5: Wire into the command tree
**Files:** Create `internal/cmd/{execute.go,execute_test.go,help.go}`, `cmd/wink/main_test.go`. Modify `internal/cmd/{root.go,version.go,root_test.go}`, `cmd/wink/main.go`, `internal/version/version.go` (json tags `version`, `commit`, `date`), `README.md`.
**Produces:** `Execute(info version.Info, args []string, io output.IO) int`; `NewRootCommand(info version.Info, io output.IO) *cobra.Command`.
Rules: root gets `SilenceErrors`; new global flags `--jq`, `--template`, `--columns` (comma separated), `--no-color`. An error raised before any `RunE` started (unknown command, bad flag, bad args) is exit 2. Invalid `-o` is rejected before the command runs. Error output: format is the requested `-o` if valid (scan raw args when parsing failed), else `json` when piped and `text` on a TTY. `json`/`yaml`: `{"error":{"status":N,"title":"…","detail":"…"}}`, `status` omitted when 0; otherwise `Error: <sanitised detail>`. Titles: `Usage error`, `Error`, or the HTTP title. `exit-codes` is a help topic whose text is built from `clierr.Codes()`. `main` detects the TTY with `term.IsTerminal` on stdout.

- [ ] Tests: unknown command, `--nope`, `version extra`, `-o xml` → 2; JSON error shape on stderr with empty stdout; `--nope -o json` on TTY → JSON; `version` piped → JSON, on TTY → the one line; `--version` → the one line; `help exit-codes` lists all 8; a command returning `clierr.FromStatus(404, …)` → 5.
- [ ] `TestPipedBinaryPrintsPlainJSON` in `cmd/wink`: build the binary, run `version` with `CLICOLOR_FORCE=1`, assert valid JSON and no `\x1b`; run `bogus`, assert exit 2.
- [ ] Update README "Output and exit codes" with `--columns`, `--no-color`, `wink help exit-codes`.
- [ ] Fail, implement, pass; `make ci` and `make snapshot`. Commit `feat: apply the output contract to every command`.
