# `--paginate`, `--if-match` and default columns (#14, part 2a): design

Status: approved, 2026-12-02. Issue: https://github.com/wink-travel/cli/issues/14. Follows query options and `--data` (design 2026-12-02-query-options-and-data-design.md) and safe mutations (2026-12-02-safe-mutations-design.md).

## Intent
Generated commands now send every request except the 10 uploads, but a list gives one page, an update cannot say which version it means, and `-o table` shows whatever fields the answer happens to hold. A person or an agent should be able to fetch a whole list with `--paginate`, update a record only if it has not changed with `--if-match`, and see a short, stable set of columns by default.

Goals: `--paginate` on the generated commands whose answer is a page; `--if-match` on the commands whose operation accepts that header; a default column list per list command, written by the generator from the response schema, and a table that shows the rows of a page.
Non-goals, left for part 2b or other issues: options for the fields of a body (`--name`); checking a body against its schema; uploads; the Kendo `list`/`page` grid answers (`PublicGridResponse*`, 14 operations, are not the page shape that `wink api --paginate` follows); other request headers; the catalog (#16).
Anti-goals: a request sent with a version the person did not give; `--paginate` offered where the platform cannot page, so that `--help` promises what is not there; a table whose columns change with the data; a value of `--if-match` quoted in an error (it may identify a record); a generated command that sends something other than what `wink api` sends for the same request.

## Constraints
- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer. A usage mistake is exit 2.
- `specs/` and `internal/cmd/generated/` are never edited by hand.
- Builds run on Bamboo with `make ci`. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.

## Approaches
- **`--paginate`:** (chosen) only on operations whose response schema is a Spring `Page` (an object with `content`, `number`, `size`, `totalPages`, `totalElements`; 29 operations today), sharing `internal/paginate` with `wink api --paginate`. Rejected: on every GET; `--help` would promise what the platform cannot do.
- **`If-Match`:** (chosen) an option `--if-match` on the 124 operations that declare the header (it is optional on all of them). Rejected: pointing people to `-H`, which `wink api` has and generated commands do not, and which `--help` does not show.
- **Columns:** (chosen, by the maintainer) the generator writes the default columns of each list operation into the table, from the schema of the answer's items. Rejected: choosing at run time from the data with a cap; the columns would change with the data and the 57-field case stays unreadable.

## `--paginate`
- The table says whether an operation's answer is a page (`Paged`). `--paginate` is declared on those operations only, with the text of `wink api`'s option. Elsewhere it is an unknown option (exit 2).
- (Our call) The pages are fetched by the code of `wink api --paginate`: one merged answer, the whole list or an error, never a part. A request that code refuses (for example a page the person asked for by hand with an option) is exit 2 with its message; nothing is sent. With `--dry-run` only the first request is shown, with the note that `wink api` gives.
- A merged page is shown as any page is (see Table).
- (As built) An operation can be a page and still not be followed: a `GET` that asks for its page in other words than the query parameter `page` (`extranet` `show-hotel-bookings_1` takes `pageNumber`) has no `--paginate`, because `paginate` would send `page` and get the first page again. Its table still shows the rows of the page. The table keeps one flag, `Paged` (the answer is a page); the command decides in `followsPages`, so 28 of the 29 have the option. Whitespace around a `--if-match` value is refused, as HTTP would drop it. After review: the advice follows a 412, and a 409 only when it speaks of the version; the default columns put `id`, `identifier`, `name`, `title` and `status` first and a list with none of them has no defaults (76 commands have them); a page whose items are not described is still followed; the page line is written only after the table is shown.

## `--if-match`
- `--if-match <version>` is an option of every operation that declares an `If-Match` parameter, in the table as `IfMatch`. It is never required and never sent unless given. The value is sent as the `If-Match` header, byte for byte: the platform's description says to echo the `version` of the record, and the CLI does not add or remove quotes.
- An empty value, or one with a control character, is exit 2 naming the option and not its value. Generation fails, naming the operation, if the option would be named like another option of the command.
- (Our call) An answer of 409 or 412 to a request that carried `If-Match` keeps the platform's error and gains one line of advice: the record changed, read it again and send its new version.
- `--dry-run` shows the header in `headers`. The value is not secret and is shown as given.

## Columns and the table
- The table gains `Columns []string` per operation: the names of the JSON fields to show by default. The generator takes the schema of one item of the answer (the items of an array, or the `content` of a page), and lists its plain fields (text, number, true or false, not objects or lists) in the order of the schema, `id` and then `name` first when there are such fields, at most 8. An operation whose answer has no such schema, or no plain field, has none and the table behaves as today.
- (Our call) Field names are those of the answer. A default column that no row of the answer has is left out, without an error; a column given with `--columns` that no row has is still exit 2, as today. `--columns` replaces the default list entirely.
- Defaults apply to `-o table` only, including when the table is chosen because the output is a terminal. `--jq`, `--template` and the other formats see the whole answer. `--columns` with them is still exit 2.
- (Our call) `-o table` of a page shows the rows of its `content`, with the default or the given columns, and a last line `page 1 of 4, 37 items` on standard error when the answer is one page of several. Of a merged `--paginate` answer the rows are all the items. Other formats show the page as it is.
- `wink api` has no defaults: it does not know the operation. Its table is as it is today.

## Generating
The table gains `Paged`, `IfMatch` and `Columns`, and the golden files change with it. The generator fails, naming the operation, for a `Paged` operation whose request cannot be paged, if that can be told from the spec, and otherwise the command refuses at run time with the message of `wink api`. Everything else of "Generating" in the #13 design stands. The README documents the three, and the count tests check them: 29 `--paginate` commands, 124 `--if-match`, and a column list on every list operation with a schema.

## Testing
- Golden files for a fixture with a page, an array, an `If-Match` operation and one without a schema.
- `--paginate`: all pages merged over the fake server, the first request refused by `wink api`'s rules, an unknown option on a non-page command, dry run.
- `--if-match`: sent as given, absent when not given, empty and control characters refused without echoing the value, 409 and 412 advice, shown in a dry run.
- Columns: schema order with `id` and `name` first and the cap of 8, a missing default column skipped, `--columns` replaces, `--jq` sees the whole answer, a page shows its rows, the line on standard error.
- Over the whole table: every generated command still sends one request, and the three counts above.

## What is left to the builder
The name and place of the run-time default in `internal/output` (it must not trip the "--columns only works with -o table" check); how the page footer is written; how the 29 and 124 counts are asserted so that a spec update that changes them is seen in the diff.
