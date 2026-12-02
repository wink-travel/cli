# Body field options and a check of the body (#14, part 2b): design

Status: approved, 2026-12-02. Issue: https://github.com/wink-travel/cli/issues/14. Follows paginate, if-match and columns (design 2026-12-02-paginate-if-match-columns-design.md) and query options and `--data` (2026-12-02-query-options-and-data-design.md).

## Intent
Generated commands send a JSON body only as `--data`. A person who wants to rename a hotel writes JSON, and a typo in it (`"nmae"`, a string for a number, a missing required field) reaches the platform, which either ignores it or answers 400. The commands should offer the plain fields of a body as options (`--name`, `--enabled`), and refuse a body the spec says is wrong before anything is sent.

Goals: an option for each plain top-level field of a JSON body, merged over `--data` with the options winning; a shallow check of the merged body against the schema, exit 2 and nothing sent.
Non-goals, left for other issues: uploads (10 multipart operations, part 2c); options for nested objects and lists, which stay in `--data`; a check that recurses into nested objects; `format` checks of dates; the catalog (#16).
Anti-goals: a value quoted in an error (a body may hold secrets); an option that sends something other than `--data` with the same JSON would send; a request sent that the spec says the platform will refuse; a spec update that quietly changes which options exist.

## Constraints
- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer. A usage mistake is exit 2.
- `specs/` and `internal/cmd/generated/` are never edited by hand. Builds run on Bamboo with `make ci`. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.

## What the specs hold
562 operations: 290 take a JSON body, 10 a multipart upload. Of the 290, 281 are objects, 6 are arrays and 3 have no schema the generator can read. 90 objects are flat (only plain fields) and 227 have at least one plain field; 1262 of their 1860 fields are plain. 134 bodies have 3 fields or fewer, 90 have 4 to 8, 27 have 9 to 15 and 30 have more than 15.

## Approaches
- **Options for every plain top-level field** (chosen, with a shallow check). Covers 227 operations. The cost is a long `--help` for the 30 operations with more than 15 fields.
- Options only for flat bodies of up to 8 fields (about 90 operations). Short `--help`, but a body with a few plain fields next to a nested part gets nothing.
- No field options, only the check. Smallest, but leaves half of the issue undone.
- Check: shallow (chosen) against a full recursive one, which needs `oneOf`/`allOf` and a much larger table.

## Field options
- The table gains `Fields []Field` per operation: for each plain top-level field of the body (text, integer, number, true or false), its name in the body, its label as an option (kebab case), its kind, its allowed values (a string enum) and whether the schema requires it. It also gains `Others []string`, the names of the fields that are not plain, which are needed to tell a field the schema knows from one it does not.
- The option is of its kind: text, integer, number, true or false (`--enabled=false` sends false), a date or date-time as text, an enum validated against its values with the message of the query options. Options are never required for cobra: the requirement is checked on the merged body (see Check), so `--data @file` alone keeps working.
- (Our call) A field whose label is taken (a path argument or flag, a query option, `--data`, `--dry-run`, `--if-match`, `--paginate`, a global flag, or another field) gets no option and stays reachable through `--data`. Failing generation, as for a query parameter, would make the real specs unbuildable. The count of these is asserted.
- Bodies that are arrays, or have no readable schema, have no options and no check.

## Merge
- The body is sent when `--data` or any field option is given. `--data` must then be a JSON object when an option is also given (exit 2 otherwise). Options replace the same field of `--data`; every other field of `--data` is sent as it was written.
- (Our call) A required body with neither `--data` nor any option is exit 2 and names both. `--data` stops being a required option for an operation that has fields, since the options can give the body.
- The same rules apply to `--dry-run`, which shows the merged body.

## Check
- Runs on the merged body of an object, before the confirmation and before anything is sent. It checks the top level only: every required field is present and not null; a plain field has the JSON type its kind says; a string enum holds an allowed value; a field the schema does not know (not in `Fields` or `Others`) is refused.
- (Our call) An unknown field is refused because the platform ignores it, which hides a typo. If a spec ever lags the platform, `wink api` sends anything.
- A failure is exit 2, names the field and, where there is one, its option, and never quotes the value or the body. Several failures are told together, up to a handful.
- An operation whose body schema uses `allOf`, `oneOf` or `anyOf` at the top is not checked, and has the options only of the plain fields it lists directly (the generator decides; the count is asserted).

## Generating
The generator reads the body schema as it reads an answer (`$ref` followed with the same loop guard and error naming the operation, OpenAPI 3.1 type arrays), keeping the order of the document. The table and golden files change with it. `TestCommittedCounts` gains the number of operations with options, the number of fields, and the number of fields left without an option because of a clash.

## Testing
- Generator: plain and nested fields, `$ref` chains, 3.1 nullable types, enums, required lists, a clash, `allOf`, an array body.
- Command, over a fake server: options alone, `--data` alone, both with options winning, an option of each kind, `--enabled=false`, a non-object `--data` with an option, a required body given nothing, each check failing (missing, wrong type, bad enum, unknown field) without echoing the value and with nothing sent, dry run showing the merged body.
- Over the whole table: every command with a body still sends one request when given a valid `--data`, and the counts above.

## As built
All 281 object bodies of the real specs are checked, 227 operations have field options (1262 fields), and no option name clashes in today's specs, so the count of clashes is asserted on a fixture only. A test over the whole table builds each operation's body from its required fields alone and finds it accepted, so the generator and the check agree with the specs. The grid operations that ask by `skip` and `take` are given those words, not page and size, in the whole-table tests.

## What is left to the builder
How the options are listed in `--help`; the wording of the messages; the exact shape of `Field` in the table; how the checks of several failures are limited.
