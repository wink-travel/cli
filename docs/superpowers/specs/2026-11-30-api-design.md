# `wink api` (#11): design

Status: approved 2026-11-30. Issue: https://github.com/wink-travel/cli/issues/11

## Intent
A person or an agent can call any platform operation today, before generated commands exist, and fall back on it later for anything a generated command gets wrong. It is modelled on `gh api`, which agents already know.

Goals: #11's scope and acceptance criteria.
Non-goals: confirmation and `--dry-run` (#17); the command generator (#12-#14); calls without a login; the sign-in server's endpoints; the partner gRPC API.
Anti-goals: wink repeating a request that changes data; part of a list passed off as all of it; a token sent anywhere but the `api` and `integrations` hosts; a script told that a request failed when the platform carried it out, without being told that it did.

## Constraints
- Requests go through the existing HTTP layer (see the HTTP client design): path rules, host routing, headers, retries, redirects, timeouts, `--debug`, problem errors and exit codes are as there.
- Accounts are found as in the accounts design.
- Output follows the existing output contract, except as said below.
- From the published schemas: most operations answer JSON, a few CSV, PDF or plain text. A page is an object with `content` (array), `number` (from 0), `size`, `totalPages`, `totalElements`, `first`, `last` and `numberOfElements`. Lists are asked for with `page`/`size` (query of a `GET`, or body of a `POST`). Grids are `POST`s with `skip`/`take` (and `filter`, `sort`, `group`) in the body, answered with the same page object; `skip` must be a whole multiple of `take`.
- Public repository: obvious fakes only. No test reaches a real keychain or a wink.travel server.

## Approaches
- **Chosen:** a paging package that recognises a pageable request, works out the next one and merges the answers, given a function that sends one request. Testable without a server; #14 can reuse it.
- Rejected: paging inside the HTTP client. The client would have to understand page formats and rewrite bodies.
- Rejected: printing each page as it arrives. It cannot give one merged result.

What `--paginate` prints:
- **Chosen:** one page object with every item in `content`, so `--jq '.content[]'` works with or without the flag.
- Rejected: a bare array of items. Scripts would change when they add the flag.

## The command
`wink api <path> [flags]`. Requests use the login of the selected profile; without one it exits 3.

(Our call) A caller may instead give its own `Authorization` header, which is then sent and no login is needed. Placeholders then accept only an account id: a name would be looked up with a different credential from the one the request carries, so it is exit 2.

### Path
- Starts with a single `/`. A full URL is refused (exit 2).
- (Our call) A query may be written in the path (`?page=0&size=10`); it is combined with the query made from fields. Its parameters may be sent in another order.
- `{account}` and `{managingEntityIdentifier}`, in the path or a query value, become the id of the account in force (`--account`, `WINK_ACCOUNT`, profile; names are looked up). With none, exit 2 with the usual advice. The account is only looked up when a placeholder is there. (Our call) "A query value" means one written in the path: placeholders are not filled in inside fields, bodies or headers.
- (Our call) `--account` without a placeholder is refused (exit 2), as it would change nothing.
- Any other `{...}` in the path is refused by the path rules. (Our call) Braces in a query are otherwise sent as written, as a filter may need them.

### Flags
- `-X, --method`: default `GET`, or `POST` when there are fields or `--input`. (Our call) Upper-cased.
- `-f, --raw-field key=value`: a string.
- `-F, --field key=value`: `true`, `false`, `null` and JSON numbers keep their type, with numbers sent exactly as written; `@file` takes the file's text as a string, `@-` standard input; anything else is a string.
- Fields make a flat JSON object. With `-X GET` or `HEAD` they go to the query instead. (Our call) A repeated key is exit 2. Keys are taken literally: nested bodies use `--input`.
- `--input file|-`: the body, sent as it is. As in `gh`, fields given with it go to the query. (Our call) Standard input can be read by one of `--input` and `@-` only.
- (Our call) `Accept` defaults to `application/json, */*;q=0.8`, so operations that answer only CSV, PDF or text work without a header.
- `-H, --header 'Name: value'`: repeatable; replaces the defaults. `Host` is refused, and so is an empty `Authorization`, which would otherwise let the profile's login be sent.
- `--host api|integrations`: overrides the choice made from the path.
- `-i, --include`: writes the status line and headers to standard output before the body, also for an error status. (Our call) `Set-Cookie` values are shown as `[redacted]`.
- `--paginate`: below.

Everything wink can check, it checks before sending: flags, fields, files, path, and that `-o`, `--jq`, `--template` and `--columns` are usable (a `--jq` or `--template` that does not parse is refused).

### Output
- A JSON answer goes through the output contract. (Our call) The default format is JSON also on a terminal, as text and tables suit nested answers poorly; `-o`, `WINK_OUTPUT` and the profile still apply. Numbers keep every digit.
- Any other answer is written as it came. To a terminal, text is made safe, and binary is refused with advice to redirect (exit 1).
- An empty answer prints nothing.
- If an answer cannot be shown (a `--jq` that fails on it, `--jq` on a CSV), exit 1, and the message says that the request was sent and answered with that status.
- A request that changes data and got no answer, by timeout or a lost connection, says that it may have reached the platform, unless it certainly never left.
- An error status exits with its mapped code and prints the usual error; the body is not copied to standard output.
- A request that changes data and is interrupted says that it may have reached the platform.

## `--paginate`
- Allowed for a `GET`, and for a `POST` whose body is a JSON object with `page` or `size`, or `skip` or `take`. Anything else is exit 2 before sending, as are `-i` and a non-empty `group` with it.
- Each answer must be a page. An answer that is not, the first included, is exit 1: wink never prints one page as if it were all. The message says that the request was sent and answered with that status, and that `--paginate` cannot follow the answer.
- (Our call) Nobody is told to run it again: a `POST` with a `size` field may be a write that has now happened, and the message says so for a `POST`.
- Starts where the request says and goes to the last page, keeping the caller's filters, sort and page size.
- Next request: a `GET` sets the query's `page`; a `page`/`size` body sets `page`; a grid body sets `skip` to the next page number times the answer's `size`, and `take` to that `size`.
- It ends when `number + 1 >= totalPages`, going by the latest answer.
- It stops with exit 1 if an answer's `number` is not the one asked for, or (our call) at more than 10 000 pages: at once when the first answer already shows that many.
- A page that fails: nothing is printed, the exit code is that error's, and the message says which page.
- Retries are unchanged: a `GET` page is retried, a `POST` page is not, so a long grid can end in exit 6.
- `--timeout` applies to each request.
- Result: the first answer's object with every item in `content`, described as one page: `number` 0, `totalPages` 1 (0 if empty), `size` and `numberOfElements` the count of items, `first` and `last` true. `totalElements` stays the server's latest, so it is larger when the caller started partway.
- Items are held in memory until the end.

## Testing
Tests first, against a fake platform. They cover: both placeholders, with and without an account; field typing and exact numbers; method inference; fields in query and body; `--input`; headers; `--include`; JSON and non-JSON answers; every error status and its exit code; refusals before anything is sent; pagination of all three request styles, including a start partway, a failure midway, an answer that is not a page, a server that ignores the page asked for, and no `POST` sent twice for one page.

## Also
README: `wink api`, with an example of each paging style.

## Left to the builder
Package layout, type names, message wording.
