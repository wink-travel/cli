# Query options and `--data` (#14, part 1): design

Status: awaiting approval, 2026-12-02. Issue: https://github.com/wink-travel/cli/issues/14. Follows the command generator (#13, design 2026-11-30-command-generator-design.md).

## Intent
Of the 562 generated commands, 311 refuse to run: 287 need a request body, 14 need query parameters, 10 are uploads. A person or an agent should be able to give query parameters as options and a body with `--data`, so that 301 of the 311 work.

Goals: every query parameter of the specs is an option of its command, checked before anything is sent; every command whose operation takes a JSON body, required or not, accepts `--data`; only uploads still refuse.
Non-goals, left for later parts of #14 or other issues: options for the fields of a body (`--name`); checking a body against its schema; `--paginate`; default table columns from the response schema; uploads; request headers such as `If-Match` (124 operations accept it); `--dry-run` and confirmation (#17, which comes next); the catalog (#16) and shortcuts (#15).
Anti-goals: a request sent with a value that the spec does not allow, or without something it requires; a generated command that sends something other than what `wink api` sends for the same request; a body or a value quoted in an error message (either may be a secret); a request sent with a body that is not JSON.

## Constraints
- Public repository: obvious fakes only, English only. No test reaches a real keychain, a browser or a wink.travel server.
- Requests, accounts, output, errors, retries and exit codes are those of `wink api` and the HTTP layer. A usage mistake is exit 2.
- `specs/` and `internal/cmd/generated/` are never edited by hand.
- Builds run on Bamboo with `make ci`. Coverage at least 80% per package; files under 400 lines, generated ones too; functions under 50.

## Approaches
- **Chosen:** typed options generated from the spec. The table records what each query parameter is (its type, whether it is required, its allowed values), so `--help` lists the options and mistakes are caught before sending. The table and the builder of #13 stay the one place that changes.
- Rejected: one generic `--query name=value`. Almost no generated code, but `--help` says nothing of what exists, and a typo is only a platform 400.

## Query options
- Every query parameter of an operation is an option named like its parameter in kebab case, in full (`--hotel-identifier`; unlike path arguments, `-identifier` is not dropped, so that the option matches the spec and `wink api`). Today that is 102 parameters on 64 operations, 43 distinct names. (Our call) A name that is no clear word is still offered: `_gl` of `show-consumable-url` becomes `--gl`.
- (Our call) The kinds are those the specs have today and the fixture shows: text, whole number, true or false, a list of text, a date, a date and time, and text with allowed values. Generation fails, naming the operation, for any other type (a number with decimals, an object, a list of anything but text, a list with allowed values) and for a name that is not letters and digits with an optional leading `_`, so that nothing is quietly turned into text.
- Kinds, as the spec types them: text; whole number (`integer`); true or false; a list; a date (`YYYY-MM-DD`) and a date and time (RFC 3339). A number, a date or a time that is not one is exit 2. Other formats, such as `uuid`, are not checked: the platform is the judge. Minimum and maximum are not checked either.
- (Our call) `managingEntityIdentifier` as a query parameter (only `settings managing-entity is-name-unique`, where it is an optional "entity to leave out of the check") is an ordinary option, `--managing-entity-identifier`. It is never filled from the account in force: that would silently leave the selected account out of the check. `--account` on that command stays exit 2.
- A true or false option is `--flag` or `--flag=false` and is sent only when given. A list is a repeatable option and is sent as repeated parameters (`include=A&include=B`); the platform accepts that and a comma list alike. A required option, of any kind, must be given: for a true or false option `--flag=false` counts, and a required list needs one value at least.
- (Our call) Allowed values (15 parameters have a fixed list, such as `state`, `period`, `type`) are compared ignoring case and sent as the spec spells them, so `--state active` sends `ACTIVE` and a mistake is exit 2 listing the allowed values. Generation fails if two allowed values differ only by case. The parameters that the descriptions list scopes for (`include`) have no list in the spec and are not checked.
- A required parameter that is not given is exit 2 naming the option. An optional one that is not given is not sent. Defaults in the spec (29 parameters) are never sent: the platform applies them.
- (Our call) An option given an empty value is exit 2, as `--account` is.
- Generation fails, naming the operation, when an option would be named like a global option, `--data`, `--help`, a path argument or flag of the same command, or another query parameter of it. Today that is never the case.
- Values are sent as one escaped query value each.
- The three operations that need one of two optional parameters (`inventory show-property-content`, `inventory show-property-reviews`, `network-grid by-city`) now work with `--url-name`, `--hotel-identifier` and so on. The CLI does not know that one is needed: the platform answers 400 when neither is given. The README says that instead of sending people to `wink api`.

## Request bodies
- (Our call) `--data` is on every command whose operation takes a JSON body, required or not: 290 operations. `--data @file.json` reads a file, `--data -` standard input, and any other value is the body itself (`--data '{"name":"x"}'`). A JSON text never starts with `@`. This differs from `wink api --input`, which takes a file or `-` only; the issue asked for these three forms.
- (Our call) The body must be one valid JSON value, as `json.Valid` says, and the 6 operations whose body is a list take one as well as the objects do. Whitespace around it is fine. Empty, a byte order mark, trailing text or two values are exit 2, with a message that does not quote it. It is sent as given, byte for byte, with the JSON content type of the HTTP layer.
- A required body that is not given is exit 2 naming `--data`. An optional body that is not given is not sent.
- Standard input can be read once, and when `--data -` takes it nobody can be asked anything on it (the account is not chosen from a list), as with `wink api`.
- Uploads (10 operations) still exit 2 before anything is sent and show the `wink api` call to use, as now. The message names uploads only.
- Optional headers, such as `If-Match`, are not offered.

## Same as `wink api`
A generated command sends the request that `wink api` sends for the same method, path, query and body: same account, host, headers, retries, output and exit codes. A test compares them, with valid JSON: `wink api --input` sends a body as it is, without checking it. The two share the code that reads standard input, fills the account and sends, so that they cannot drift: the generated commands do not get a copy of it. The `Content-Type` is the HTTP layer's, set when there is a body.

## What users see
- `--help` lists the options with their type, allowed values and whether they are required, and an example that includes the required ones, with `<label>` where a value goes, and `--data @body.json`. Allowed values are in the option's help, not in the example.
- The README replaces "not usable yet" with what remains (uploads) and documents `--data` and the options.
- **Nothing asks for confirmation**, and about 260 more commands that change data now run as soon as they are typed. The README says so until #17. (Our call) #17 follows directly. This part is merged as usual, and no release is tagged before #17: there is no release yet, and releases are made by hand with `release.bash`, so nothing else needs a guard.

## Generating
The table gains the query parameters (kind, required, allowed values) and says whether a body is offered and whether it is required (today it only says that one is required). Uploads become the only thing that makes a command refuse, so the refusal code shrinks to them, and the golden files of #13 change with the table. Reviewers see in the diff which commands gain which options when the specs change. Everything else of "Generating" in the #13 design stands.

## Acceptance
- Golden tests on a fixture spec with every kind of parameter and body.
- Tests against a fake server for each kind of option, a list, a true or false option, allowed values, a required option, empty values, escaping; for `--data` from a file, standard input and inline, with invalid JSON and a missing file; and for equality with `wink api`.
- The count test: of all operations only the 10 uploads are refused, and every other command sends one request.
- The README.

## Left to the builder
The types of the table, how an option's kind is represented and checked, the messages, and how the larger table is split into files.
