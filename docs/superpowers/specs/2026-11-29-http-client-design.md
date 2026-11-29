# HTTP client core (#3): design

Status: draft. Issue: https://github.com/wink-travel/cli/issues/3

## Intent
Every command that calls the platform goes through one HTTP layer, so headers, hosts, retries, errors and tracing are right in one place.

Goals: #3's scope and acceptance criteria.
Non-goals: logging in, storing or refreshing tokens (#5-#9); `wink api` and pagination (#11); choosing an account (#10).
Anti-goals: a token sent anywhere but the `api` and `integrations` hosts of the resolved settings; a token or secret in a trace or error message; a request that changes data being repeated.

No command calls the platform yet, so tests against a fake server are the proof.

## Approaches
- **Chosen:** our own `internal/api` package on `net/http`.
- Rejected: `hashicorp/go-retryablehttp`. It retries `POST` by default, and we would override its methods, waits and logging while adding dependencies to a program that handles tokens.

## Request
- Built from the resolved settings (#2): `api`, `integrations` and `iam` hosts.
- A request gives a method, a path, query, headers and a body held in memory, so it can be sent again.
- The path must start with a single `/`, hold no `.` or `..` segments (encoded or not) and no backslash. Full URLs are refused. A refused path is exit 2.
- Host: `integrations` for `/api/channel-manager/…` and `/api/managing-entity/{id}/channel-manager/…`, else `api`. A caller may name `api`, `integrations` or `iam`.
- Headers: `Accept: application/json`, `Wink-Version: 2.0`, `User-Agent: wink-cli/<version> (<os>/<arch>)`, and `Content-Type: application/json` when there is a body. A caller may replace `Accept`, `Content-Type` and `Authorization`; `Host` cannot be set.
- No cookies are kept. TLS is always verified. The usual proxy variables apply.

## Tokens
A token source is an interface: give the current token (or none), and replace a rejected one. #3 ships only the empty source.
- The token goes to `api` and `integrations` only. Requests to `iam` never carry it (the OAuth calls of #5 and #7 send their own credentials).
- On 401, the source is asked once for a new token; if it gives one, the request is sent once more, whatever its method, since a rejected request was not processed.
- #6 must give a token only when the resolved hosts match the ones the login was made against (#2).

## Time and retries
- `--timeout` (new global flag, default `60s`, must be positive) is the total for one request: every attempt, wait, redirect and token refresh. Connecting is limited to 10s per attempt.
- Retried: `GET`, `HEAD`, `PUT`, `DELETE` only, on 429, 502, 503, 504, a reset connection, or a connection closed before any response.
- At most 4 attempts. Waits double from 0.5s up to 8s, with jitter. `Retry-After` (seconds or date) is used on 429 and 503.
- If the wait would pass the deadline, wink stops at once with that response's error (429 exits 6).

## Redirects
Followed only for `GET` and `HEAD`, only to the same scheme, host and port, at most 5. Anything else is an error (exit 1) that names the target without its query.

## Responses and errors
- The caller gets status, headers and body, also when the status is an error.
- Outside 2xx the error carries the exit code of #4's mapping.
- From a problem body: `title`, `detail`; `requestId`; `code`; and for 400 and 422 the failing fields, which the platform puts as top-level members beside `title` and `detail`. Every other string member is a field. In a body whose `detail` is `Validation failed`, `code` is a field too, since a request field may have that name. The status is the one on the response line, not the body's.
- A body that is not a problem document is not repeated in the message; the status text is used.
- `json` and `yaml` errors gain `code`, `requestId` and `fields` when present. Text errors list each field on its own indented line. Server strings are sanitized as in #4.
- No response, a timeout, or TLS failure: exit 1, naming method, host and path, never the query.

## Debug
`--debug` writes to stderr: method and URL, request headers, status, response headers, timing, and each retry, wait and redirect. No bodies.
Redacted: `Authorization`, `Proxy-Authorization`, `Cookie`, `Set-Cookie`, and any header or query parameter whose name holds `token`, `secret`, `password`, `key`, `auth`, `session`, `sig` or `code`, including inside `Location`. The current token is also replaced wherever else it appears. Lines are sanitized. The format is not a contract.

## Left to the builder
Type and file names, the exact trace layout, message wording.

## Testing
Tests first, against `httptest` servers: headers; host routing; the retry matrix including no retry on `POST` and `PATCH`; the time budget and `Retry-After`; redirects; problem bodies; the 401 hook; and no bearer token in any `--debug` or error output. Coverage stays at 80% or more.
