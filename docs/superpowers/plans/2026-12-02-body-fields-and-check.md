# Body field options and a check of the body Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Generated commands offer the plain top-level fields of a JSON body as options, merge them over `--data`, and refuse a body the schema says is wrong before anything is sent.

**Architecture:** The generator reads each JSON body schema (reusing `resolve`, `node` and `orderedProperties` of `response.go`) and writes `Fields`, `Others`, `Required` and `Checked` into the table. Package `internal/cmd` declares one option per field, merges them over `--data` (`operation_fields.go`) and checks the merged body (`operation_check.go`) in `operationCall`, before the confirmation and before the account lookup.

**Tech Stack:** Go 1.26, cobra/pflag, encoding/json. Toolchain: `export PATH=/opt/homebrew/bin:$PATH` and `GOPATH=/Users/crash/go`; `make generate`, `make ci`.

**Spec:** docs/superpowers/specs/2026-12-02-body-fields-and-check-design.md

## Global Constraints

- Public repo: obvious fakes only, English only; no test reaches a real keychain, a browser or a wink.travel server.
- `specs/` and `internal/cmd/generated/` are never edited by hand; files under 400 lines (generated ones too), functions under 50 lines, coverage at least 80% per package.
- A usage mistake is exit 2 (`clierr.Usagef`); a message names the field and its option and never quotes a value or the body.
- Commit trailer: `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. One commit per task, conventional style ending in `(#14)`.
- Uploads (`Upload` operations), array bodies and bodies with no readable schema get no options and no check.

## Review Focus

- `--name ""` sends an empty string (it can clear a field); only a query option refuses empty. Test in Task 2.
- `--enabled=false` sends false and a missing `--enabled` sends nothing. Task 2.
- `--data` that is `null`, a list or text, given with an option, is exit 2. Task 2.
- A required field that is `null` in `--data` counts as missing. Task 3.
- A wrong-typed or unknown value holding a fake secret never appears in stdout or stderr. Task 3.
- `--data` alone, with no option, is sent byte for byte as before (no re-encoding). Task 2.
- An integer field given `1.5`, `1e3` or `"7"` in `--data` is refused; `7` passes. Task 3.

---

### Task 1: The generator writes the fields

**Files:**
- Modify: `internal/operation/operation.go`, `internal/generate/build.go` (`describe`), `internal/generate/response.go` (`node` gains `Enum`, `Format`, `Required`, `AllOf`, `OneOf`, `AnyOf`), `internal/generate/render.go`
- Create: `internal/generate/body.go`, `internal/generate/body_test.go`
- Modify tests: `internal/generate/build_test.go`, golden `testdata/golden/widgets_1.go.txt` (regenerate with `-update`), `internal/cmd/operations_table_test.go`

**Interfaces:**
- Produces in `operation`: `const Number Kind = "number"`; `type Field struct { Name, Label string; Kind Kind; Values []string }`; on `Operation`: `Fields []Field` (plain top-level fields that get an option, document order), `Others []string` (every other top-level name, including plain fields whose label is taken), `Required []string` (the schema's required names), `Checked bool` (the body is an object schema with `properties` and no top-level `allOf`/`oneOf`/`anyOf`).
- Produces in generate: `func bodyOf(schemas map[string]json.RawMessage, raw rawOperation, taken []string) (fields []operation.Field, others, required []string, checked bool, err error)`, called from `describe` for a JSON body, with `taken` = reservedFlags, ownOptions, the labels of `Positional`, `Flags` and `Query`. It follows `$ref` as `answerOf` does (error names the operation).

- [ ] **Step 1: Write the failing tests** in `body_test.go` (use the `answering`-style helper to build a spec with a request body): plain fields in document order with kinds text, integer, number, boolean, date, date-time; a string enum gives `Values`; nested object and list go to `Others`; a 3.1 `["string","null"]` field is plain; `required` is kept; a field labelled like a path flag, a query option, `data` or another field is in `Others` and not `Fields`; a `$ref` chain works, a missing ref fails naming the operation; `allOf` at the top gives `Checked=false` and still lists its direct plain properties; an array body and an upload give nothing and `Checked=false`.
- [ ] **Step 2: Run** `go test ./internal/generate -run Body`. Expected: FAIL, `bodyOf` undefined.
- [ ] **Step 3: Implement** the types, `bodyOf` and the call in `describe`; label = `kebab(name)`, which must match `nameShape` or the field goes to `Others`. `render.go` writes `Fields` one per line (`{Name: "x", Label: "x", Kind: operation.Text},`), `Others` and `Required` as `quotedList`, and `Checked` with `flag`; keep `entryOf` under 50 lines by moving the new writes into a helper `bodyEntry`.
- [ ] **Step 4: Run** `go test ./internal/generate -update` once to refresh the golden file, read its diff, then `make generate`. Expected: PASS and the table changes; `TestCommittedTable` passes; every generated file is under 400 lines.
- [ ] **Step 5: Add to `TestCommittedCounts`** the asserted numbers of operations with `Fields` and of fields (take them from the run, and read a sample of the table to see they are plausible, about 227 operations and no more than 1262 fields). Run `go test ./internal/cmd -run Counts`. Expected: PASS.
- [ ] **Step 6: Commit** `feat: write the fields of each body into the table (#14)`.

### Task 2: Field options and the merge

**Files:**
- Create: `internal/cmd/operation_fields.go`, `internal/cmd/operation_fields_test.go`
- Modify: `internal/cmd/operations.go` (`newOperationCommand`, `example`), `internal/cmd/operation_data.go` (`requireDataOption`), `internal/cmd/operation_run.go` (`operationCall`), `internal/cmd/dryrun.go` only if the merged body is not shown by the existing path

**Interfaces:**
- Consumes: Task 1's `o.Fields`, `o.Required`.
- Produces: `func addFieldOptions(command *cobra.Command, o operation.Operation)` (text and date kinds a string option, integer an int64 option, number a float64 option, boolean a bool option; enum values and `(required)` in the usage; never required for cobra); `func mergedBody(cmd *cobra.Command, o operation.Operation, data []byte) ([]byte, error)`, which returns `data` untouched when no field option was given, otherwise a JSON object made of `data` (which must be an object, else exit 2 naming `--data`) with each given option set as its typed value (keys written sorted, other values kept as raw JSON); an enum option is matched without regard to case and sent in the spec's spelling; a date or date-time option is validated as the query options do; an integer or number option that does not parse is exit 2. `requireDataOption` no longer marks `--data` required when `len(o.Fields) > 0`; instead `mergedBody` returns exit 2 naming `--data` and an option when the body is required and neither was given.

- [ ] **Step 1: Write the failing tests** against a made-up table (as `pagedTable` does) with a fake server: options alone make the body; `--data` alone is sent byte for byte; both, options win and other `--data` fields stay; one option of each kind; `--enabled=false` sends false and none sends nothing; `--name ""` sends ""; enum matched case-insensitively and sent in spec spelling, a wrong value is exit 2 naming the option; `--data '[1]'`, `null` and `"x"` with an option are exit 2; a required body with neither is exit 2 naming both; `--help` lists the options; `--dry-run` shows the merged body. Every refusal sends nothing.
- [ ] **Step 2: Run** them. Expected: FAIL (unknown options).
- [ ] **Step 3: Implement** the two functions and wire them: `addFieldOptions` in `newOperationCommand` after `addDataOption`; `mergedBody` in `operationCall` right after `readData`; add one optional field example to `example` only if a field is required (`--<label> <label>`).
- [ ] **Step 4: Run** `go test ./internal/cmd`. Expected: PASS, including the older tests that give `--data` alone.
- [ ] **Step 5: Commit** `feat: add an option for each plain field of a body (#14)`.

### Task 3: The check of the body

**Files:**
- Create: `internal/cmd/operation_check.go`, `internal/cmd/operation_check_test.go`
- Modify: `internal/cmd/operation_run.go` (`operationCall`)

**Interfaces:**
- Consumes: Task 1's `Fields`, `Others`, `Required`, `Checked`; Task 2's `mergedBody`.
- Produces: `func checkBody(o operation.Operation, body []byte) error`, called in `operationCall` on the merged body, only when `o.Checked` and a body exists, before `mustAsk`. It returns nil or one `clierr.Usagef` error that lists up to 5 failures in schema order (then "and N more"): a required name missing or null; a plain field of the wrong JSON type (text, whole number as a JSON number that `strconv.ParseInt` accepts, number, true/false; null is allowed for an optional field); a text enum value not exactly one of `Values`; a name in neither `Fields` nor `Others`. Each failure names the field and, if it has one, `--label`; none quotes a value. A body that is not a JSON object is left to the server (nil).

- [ ] **Step 1: Write the failing tests** (table-driven over a made-up `Checked` operation): each failure kind; a null required field; integer `7` passes while `1.5`, `1e3` and `"7"` fail; an unknown field is refused and a field of `Others` passes; optional null passes; more than 5 failures are cut; a fake secret in a wrong-typed and in an unknown field is absent from stdout and stderr; `Checked=false` operations send anything; the refusal sends nothing, also with `--dry-run`; with an enum option the check passes.
- [ ] **Step 2: Run** them. Expected: FAIL.
- [ ] **Step 3: Implement** `checkBody` (decode to `map[string]json.RawMessage`; walk `Required`, then `Fields`, then the remaining names sorted) and call it.
- [ ] **Step 4: Run** `go test ./internal/cmd`, then add to `operations_table_test.go` a test that every `Checked` operation with `Required` names refuses `--data '{}'` and that every operation with a body, given a body made of its required fields only (a text, number, true or false value by kind, `{}` or `[]` or `"x"` for `Others`), passes the check (call `checkBody` directly). Expected: PASS. If a real operation fails this, the generator or check is wrong: fix that, never the test.
- [ ] **Step 5: Commit** `feat: check the body against its schema before sending (#14)`.

### Task 4: Documentation and a whole run

**Files:** `README.md`, `CONTRIBUTING.md`, the design doc (an "As built" line if anything differs), the plan.

- [ ] **Step 1: README** ("Resource commands"): one bullet on field options (merge, options win, empty text allowed, nested stays in `--data`) and one on the check (what is refused, exit 2, never quotes values, `wink api` sends anything). **CONTRIBUTING:** the table now also records fields and required names; `TestCommittedCounts` names the numbers.
- [ ] **Step 2: Run** `make ci`. Expected: lint, vet, race tests, generator drift check and govulncheck all pass; coverage of each package at least 80% (`cmd/wink` stays as it was).
- [ ] **Step 3: Commit** `docs: describe the body options and the check (#14)`.
