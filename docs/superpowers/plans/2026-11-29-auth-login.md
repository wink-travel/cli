# wink auth login Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** `wink auth login` signs in with the OAuth 2.0 device flow and stores the login (#5).

**Architecture:** `internal/auth` speaks the device flow over `internal/api`; `internal/browser` opens the page; `internal/cmd` applies the profile rules, shows the code, and commits login then profile.

**Tech Stack:** Go 1.26, the existing packages. No new dependencies.

**Spec:** docs/superpowers/specs/2026-11-29-auth-login-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: no secrets; test tokens are obvious fakes.
- **No test may reach a real keychain, open a real browser, or contact a wink.travel server.** Tests use `httptest`, a fake keychain, a fake opener and an injected clock.
- Client id `wink-cli`; grant `urn:ietf:params:oauth:grant-type:device_code`; default interval 5s; `slow_down` adds 5s; `openid` is never sent.
- Coverage at least 80% in each package. `make ci` green before review. Branch `feat/auth-login`; conventional commits, signed.

## Review Focus
1. The device code or a token in stdout, stderr, `--debug` or an error, also when the server echoes it (Tasks 3, 5).
2. A hostile device answer: a verification address elsewhere, with user info, or not http(s); control characters in the code; zero, negative or huge `interval`/`expires_in`; an empty token (Tasks 2, 3).
3. A failed, denied, expired or interrupted login leaves `config.yaml` and the credential store as they were (Task 5).
4. The profile deleted, re-created or changed while the person was approving (Task 5).
5. A `BROWSER` value or address that could become a shell command or an extra argument (Task 4).

---

### Task 1: What config and the credential store must offer
**Files:** Modify `internal/config/store.go`, `internal/credential/store.go`; tests beside them.
**Produces:**
- `config.NewID() string` (32 hex digits; `withIDs` uses it)
- `(*credential.Store) Inspect(ctx, profileID string) (login Login, found bool, err error)`: the stored login whatever its hosts, for deciding only. Missing or unusable is not found; a failing or unseen keychain and a newer format are errors.
- `(*credential.Store) Probe(ctx) error`: saves and deletes a trial login under a random id by the same rules, without warnings, and leaves no file.
- `(*credential.Store) Protection(profileID string) string`: `"keychain"`, `"file"` or `""`.

- [ ] Tests `TestInspect`, `TestProbe` (working, absent, failing; insecure; nothing left in the directory or keychain), `TestProtection`, `TestNewID`.
- [ ] Fail, implement, pass. Commit `feat: let a login check what can be stored`.

### Task 2: Asking for a code
**Files:** Create `internal/auth/{device.go,scopes.go,claims.go}` and tests.
**Consumes:** `api.Client`, `api.Request{Host: api.IAMHost}`.
**Produces:**
- `type Doer interface{ Do(context.Context, api.Request) (*api.Response, error) }`
- `DefaultScopes() []string` (27), `CleanScopes(requested []string) (scopes []string, droppedOpenID bool, err error)`
- `type Code struct{ DeviceCode credential.Secret; UserCode, VerificationURI, VerificationURIComplete string; Interval, ExpiresIn time.Duration }`
- `RequestCode(ctx, c Doer, iam string, scopes []string) (Code, error)`
- `type Identity struct{ UserID, Username, FullName string }`; `IdentityOf(accessToken string) Identity` (unverified claims; zero when unreadable)

Rules: form body `client_id`, `scope` (space separated), `Content-Type: application/x-www-form-urlencoded`. Both addresses must be http(s), without user info, on the same scheme, host and port as `iam`; the user code and addresses are sanitized and non-empty. Interval default 5s, between 1s and 60s; `expires_in` required, positive, capped at 30m. An OAuth error body becomes `*clierr.Error` (exit 1) naming `error` and `error_description`.

- [ ] Tests `TestDefaultScopes`, `TestCleanScopes` (openid in any case, blanks, duplicates, empty), `TestRequestCode`, `TestRequestCodeRefuses` (Review Focus 2), `TestIdentityOf`.
- [ ] Fail, implement, pass. Commit `feat: request a device code`.

### Task 3: Polling for tokens
**Files:** Create `internal/auth/poll.go` and test.
**Produces:**
- `type Tokens struct{ AccessToken, RefreshToken credential.Secret; Expiry time.Time; Scopes []string }`
- `type Clock struct{ Now func() time.Time; Sleep func(context.Context, time.Duration) error }`; `SystemClock() Clock`
- `Poll(ctx, c Doer, code Code, clock Clock) (Tokens, error)`

Rules: wait `interval` before each poll; the spec's table of answers; 429, 5xx, transport failures and a cut-off answer are passed over; after an answer that never arrived whole, `access_denied`/`invalid_grant` says approval may have gone through. Exit 3 for denied, spent, expired and out of time. A 200 without an access token is an error. The device code is blanked from every message. A cancelled context returns `context.Canceled`.

- [ ] Test `TestPoll` (every answer, interval growth, expiry by clock, uncertain outcome, device code echoed, cancel).
- [ ] Fail, implement, pass. Commit `feat: poll for the device tokens`.

### Task 4: Browser and Ctrl-C
**Files:** Create `internal/browser/browser.go` and test, `cmd/wink/signal.go` and test. Modify `internal/cmd/execute.go`, `cmd/wink/main.go`.
**Produces:**
- `browser.Command(goos string, lookupEnv func(string) (string, bool), url string) (name string, args []string, ok bool)`; `browser.Open(goos string, lookupEnv, url string, start func(name string, args ...string) error) error`; `browser.Start`
- `cmd.ExecuteContext(ctx context.Context, info, args, streams) int` (`Execute` calls it with the background context)

Rules: `BROWSER` set and empty means do not open (`ok` false); set and non-empty names the program, with the address as its one argument; else `open`, `xdg-open`, or `rundll32 url.dll,FileProtocolHandler`. Only `http`/`https` addresses; no shell. `Start` does not wait. The first interrupt cancels the context and restores the default, so a second ends the process.

- [ ] Tests `TestCommand` (Review Focus 5), `TestOpen`, `TestTheFirstInterruptCancels`, `TestExecuteContext`.
- [ ] Fail, implement, pass. Commit `feat: open the browser and cancel on interrupt`.

### Task 5: The command
**Files:** Create `internal/cmd/{auth.go,login.go,login_rules.go}` and tests. Modify `internal/cmd/root.go`.
**Consumes:** Tasks 1-4.

Rules: `wink auth login [--scopes] [--no-browser] [--insecure-storage] [--allow-custom-hosts]`, annotated as a command that resolves for itself; `--account` is refused. Order: choose profile and environment (spec "Profile and environment"); custom-host check; refuse replacing a login made for other hosts; `Probe`; request code; show (interactive: `streams.ErrTTY`, else one JSON line); open browser; poll; save under the existing or a new id with `context.WithoutCancel`; write the profile after re-checking (same id, or unchanged when it had none; the rule still holds), removing the login when that fails; `GET /api/profile` (404 accepted); say who on stderr, warn on a changed `user_id`; render `{userId, username, name, profile, env, scopes, expiresAt, storage}` with the text line `Logged in as <name> (<username>) on <env>.` An interrupt before tokens: "login cancelled"; during `/api/profile`: "the login was saved". Test seams are package variables: clock, opener, `lookupEnv`.

- [ ] Tests against a fake AS and API through the whole command: success (each format, terminal and not), every refusal of the rules, claim of an unused profile, `WINK_ENV` refusal, custom hosts with and without the flag, host variables noted, probe failure stops before any request, denied/expired/cancelled leave everything as it was (Review Focus 3), profile changed meanwhile (4), user change warning, `/api/profile` 404 and 500, browser conditions, `openid` never sent, no secret anywhere with `--debug` (1).
- [ ] Fail, implement, pass. Commit `feat: add wink auth login`.

### Task 6: Documentation
**Files:** Modify `README.md`.

- [ ] "Authentication": how to log in, the options, what an agent sees without a terminal, remembered consent, custom hosts, that a login lasts an hour until refresh exists; keep unbuilt commands marked as planned; the "work in progress" note names `wink auth login` as existing.
- [ ] `make ci` and `make snapshot`. Commit `docs: describe wink auth login`.
