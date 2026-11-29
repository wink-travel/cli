# HTTP Client Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** One HTTP layer for every platform call (#3).

**Architecture:** A new `internal/api` package builds, sends, retries and traces requests and turns failures into `clierr.Error`. `internal/cmd` only renders the richer errors and declares `--timeout`.

**Tech Stack:** Go 1.26, standard `net/http`. No new dependencies.

**Spec:** docs/superpowers/specs/2026-11-29-http-client-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: no secrets, and test tokens are obvious fakes.
- Headers: `Accept: application/json`, `Wink-Version: 2.0`, `User-Agent: wink-cli/<version> (<os>/<arch>)`.
- Default timeout 60s total; connect 10s; at most 4 attempts; waits 0.5s doubling to 8s with jitter; at most 5 redirects.
- Tests use `httptest` and injected clock, sleep and jitter; no test really waits more than a second.
- Coverage at least 80% in each package. `make ci` green before review.
- Branch `feat/http-client`; conventional commits, signed.

## Review Focus
1. A path that tries to leave the host (`//evil.test/x`, `https://evil.test`, `/a/%2e%2e/b`, `/\\evil.test`, `/@evil.test`, a path holding `?` or `#`): refused, or kept on the chosen host with nothing smuggled into the query (Task 2).
2. A server that echoes the token in a header, a problem `detail`, a field name or a `Location`: never printed (Tasks 3, 4).
3. A `POST` carrying `Idempotency-Key` over a reused connection that drops: reaches the server once (Task 5).
4. A huge, past or garbage `Retry-After`: stop at once, or fall back to backoff; never hang or spin (Task 5).
5. Ctrl-C or a hung server mid-body: returns within the timeout with exit 1 (Task 5).

---

### Task 1: Richer errors
**Files:** Modify `internal/clierr/clierr.go`, `internal/cmd/execute.go` and their tests.
**Produces:** `clierr.Error` gains `Reason string` (the platform's `code`), `RequestID string`, `Fields map[string]string`.

Rules: `json`/`yaml` errors add `code`, `requestId`, `fields`, each omitted when empty. Text errors print the detail line, then one sanitized `  name: message` line per field in name order, then `  request id: …` when present.

- [ ] Tests `TestErrorsCarryFieldsAndRequestID` (json, yaml, text; hostile field names and messages cannot add lines in text).
- [ ] Fail, implement, pass. Commit `feat: report field errors and request ids`.

### Task 2: Targets
**Files:** Create `internal/api/target.go` and test.
**Consumes:** `config.Hosts`.
**Produces:** `type Host int` (`AutoHost, APIHost, IntegrationsHost, IAMHost`); `resolveURL(hosts config.Hosts, host Host, path string, query url.Values) (*url.URL, Host, error)` returning the host actually used.

Rules: `path` is the escaped path: one leading `/`, no `?`, `#`, backslash, space or control character, no segment that decodes to `.` or `..` or holds an encoded `/` or `\`. Query comes only from `query`. Auto picks integrations for `/api/channel-manager/…` and `/api/managing-entity/{id}/channel-manager/…` (also without a trailing part). The result's scheme and host must equal the chosen host's. Errors are `clierr.Usagef`.

- [ ] Tests `TestResolveURLRoutes` (table incl. look-alikes `/api/channel-managers/x`, `/api/x/channel-manager`), `TestResolveURLRefuses` (Review Focus 1), `TestResolveURLKeepsEscapes` (`%20`, `%3A`, query with `&`).
- [ ] Fail, implement, pass. Commit `feat: route requests to the platform hosts`.

### Task 3: Redaction and trace
**Files:** Create `internal/api/{redact.go,trace.go}` and tests.
**Produces:** `redactor` with `secret(value string)`, `text(string) string`, `url(*url.URL) string` (no user info or fragment, secret query values blanked), `header(name string, values []string) string`; `tracer{w io.Writer; r *redactor}` whose nil writer is silent.

Rules: a name is secret when, lower-cased, it is `cookie`/`set-cookie` or holds `token`, `secret`, `password`, `key`, `auth`, `session`, `sig` or `code`. `secret("Bearer abc")` also registers `abc`; values under 4 characters are ignored. Blanked values print as `[redacted]`. `Location` is redacted as a URL. Every trace line is sanitized with `output.Sanitize`; lines start `> `, `< ` or `* `.

- [ ] Tests `TestRedactor`, `TestTraceLinesAreSafe`.
- [ ] Fail, implement, pass. Commit `feat: redact secrets from request traces`.

### Task 4: Sending, tokens, redirects and errors
**Files:** Create `internal/api/{client.go,token.go,problem.go}` and tests.
**Consumes:** Tasks 1-3.
**Produces:**
- `type TokenSource interface{ Token(context.Context) (string, error); Refresh(ctx context.Context, rejected string) (string, error) }` (`""` means none); `type NoToken struct{}`
- `type Options struct{ Hosts config.Hosts; Version string; Tokens TokenSource; Timeout time.Duration; Debug io.Writer; TLS *tls.Config }` (`TLS` nil outside tests); `const DefaultTimeout = 60 * time.Second`; `New(Options) *Client`
- `type Request struct{ Method, Path string; Query url.Values; Header http.Header; Body []byte; Host Host }`
- `type Response struct{ Status int; Header http.Header; Body []byte }`
- `(*Client) Do(ctx context.Context, r Request) (*Response, error)`: the response is non-nil whenever one arrived

Rules: headers, token, 401 and redirect rules as in the spec; a `Host` header or an invalid method or header is a usage error. No cookie jar. Problem bodies (any `json` content type with a string `title` or `detail`) as in the spec; fields only for 400 and 422; `code` is a field when `detail` is `Validation failed`; every string taken from the server passes the redactor. Transport failures are `*clierr.Error{Code: General, Title: "Network error"}` naming method, scheme, host and escaped path, never the query.

- [ ] Tests `TestDefaultHeaders`, `TestCallerHeaders`, `TestTokenGoesOnlyToPlatformHosts`, `TestUnauthorizedRefreshesOnce` (GET and POST; not for a caller's `Authorization`, not for `iam`, not when refresh gives `""` or the same token), `TestRedirects` (same host followed; other host, port, scheme, `POST`, user info, sixth hop refused; no second server is ever contacted), `TestProblemErrors` (every status of #4; validation fields; HTML body not repeated), `TestNoSecretInTraceOrError` (Review Focus 2).
- [ ] Fail, implement, pass. Commit `feat: add the platform http client`.

### Task 5: Retries and the time budget
**Files:** Create `internal/api/retry.go` and test. Modify `client.go`.
**Produces:** unexported `now`, `sleep`, `jitter` on `Client` for tests.

Rules: the spec's retry table. "No connection was made" means a `*net.OpError` with `Op` `dial` or `proxyconnect`. Reset includes `ECONNRESET`, Windows errno 10054, `io.EOF` and `io.ErrUnexpectedEOF`, also while reading a `GET` body. Jitter keeps a wait between half and all of its value. `Timeout` covers the whole of `Do`. Methods other than `GET`/`HEAD` go over a fresh HTTP/1.1 connection (keep-alives and HTTP/2 off), so `net/http` cannot replay them.

- [ ] Tests `TestRetryMatrix` (method × failure, counting server hits, incl. no retry on `POST`/`PATCH`, and `PUT`/`DELETE` only on 429 and dial failure), `TestRetryAfter` (seconds, date, Review Focus 4), `TestBackoffDoublesAndCaps`, `TestTimeoutCoversEverything` (Review Focus 5, cancel too), `TestWritesAreNeverReplayed` (Review Focus 3).
- [ ] Fail, implement, pass. Commit `feat: retry requests that are safe to repeat`.

### Task 6: Flags and documentation
**Files:** Modify `internal/cmd/{root.go,settings.go}` and tests, `README.md`.

Rules: global `--timeout <duration>` default `api.DefaultTimeout`, "time allowed for one request"; zero or negative is exit 2. README gains a short "Requests" section (timeout, retries, redirects, `--debug` and what it hides); nothing claims a command calls the platform yet.

- [ ] Tests `TestTimeoutFlag` (`5s` accepted; `0`, `-1s`, `soon` exit 2).
- [ ] Fail, implement, pass; `make ci` and `make snapshot`. Commit `feat: add the --timeout flag`.
