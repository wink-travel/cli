# wink auth status, token and logout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `wink auth status`, `wink auth token` and `wink auth logout`, the last revoking the refresh token on the server when the platform allows it.

**Architecture:** `credential.Store` gains one operation that hands a login to a function and removes it under its lock. `auth` gains the revocation request. Each command has its own file in `internal/cmd`.

**Tech Stack:** Go 1.26, cobra. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-30-auth-status-token-logout-design.md`

## Global Constraints

- Public repository: no secret in code, tests or logs. Test tokens are obvious fakes.
- No test reaches a real keychain, opens a browser or contacts a wink.travel server.
- English only. Output follows the output contract; exit codes are those of `clierr`.
- Coverage at least 80% per package; files under 400 lines, functions under 50.
- No token in stderr, `--debug` output or an error.
- Revocation: `POST /oauth2/revoke` with `token`, `token_type_hint=refresh_token`, `client_id=wink-cli`, to the login's own sign-in server, at most 10 s or `--timeout` when less. Revoked means 200.
- TDD. `make ci` passes at the end of the last task. Commits are signed.

## Review Focus

1. The revocation endpoint answers 302 to a sign-in page (what a refusal may look like today): "not revoked", nothing follows it, the login is still removed. (Task 2, Task 3)
2. The sign-in server repeats the refresh token in its error body: it is shown nowhere, with or without `--debug`. (Task 2, Task 3)
3. `logout` on a fresh install, where `default` has no id and there is no credentials directory: "was not signed in", exit 0, keychain untouched, nothing sent. (Task 3)
4. `token` with `WINK_OUTPUT=json`, as an agent may have set: stdout is still the bare token. (Task 4)
5. The keychain fails during `logout`: the file is removed, `error` says the key remains, exit 1. (Task 3)

---

### Task 1: Ending a login in the store

**Files:** Create `internal/credential/end.go`; Test `internal/credential/end_test.go`

**Interfaces — Produces:**
```go
// End hands the login of the profile to last and removes it, both under the profile's lock.
func (s *Store) End(ctx context.Context, profileID string, last func(Login, error)) (found, removed bool, err error)
// Stored reports whether the profile has a login file, readable or not.
func (s *Store) Stored(profileID string) bool
```

`last` is called once, only when there is a login file: with the login (any hosts), or with a zero login and why it cannot be read. `found`: there was a file. `removed`: it was there and is gone. Removal runs with `context.WithoutCancel(ctx)` through the existing `remove`. No valid id, no directory, or neither file nor lock file: nothing happens, no error.

- [ ] **Step 1: Write the failing tests** (use `newFixture`, `testLogin`, `profileA`, `code`).
```go
func TestEnd(t *testing.T)            // saved login: last gets it (sameLogin), found && removed, file and key gone, Stored true before and false after
func TestEndWithNothing(t *testing.T) // "", "nonsense", profileA never saved, Store with Dir "": last not called, false, false, nil; keyring untouched
func TestEndOtherHosts(t *testing.T)  // a login for any hosts is handed over (End takes none)
func TestEndUnreadable(t *testing.T)  // {"version":9}; "garbage"; keychain entry gone: last gets an error and a zero login; removed
func TestEndKeychainFails(t *testing.T) // keyring.fail = locked: last gets an error; found && removed; err mentions the key in the keychain
func TestEndHoldsTheLock(t *testing.T)  // inside last, an Update in a goroutine does not return; after End it returns AuthRequired
func TestEndAfterInterrupt(t *testing.T) // last cancels ctx: the login and the key are still removed
func TestEndWaitingIsInterrupted(t *testing.T) // lock held elsewhere (fsutil.Lock), ctx cancelled: context.Canceled, file stays
```
- [ ] **Step 2:** `go test ./internal/credential/` — Expected: FAIL, `store.End undefined`.
- [ ] **Step 3:** Implement the two methods.
- [ ] **Step 4:** `go test ./internal/credential/` — Expected: ok.
- [ ] **Step 5:** Commit `feat: end a login under its lock`.

### Task 2: The revocation request

**Files:** Create `internal/auth/revoke.go`; Test `internal/auth/revoke_test.go`

**Interfaces — Produces:**
```go
// Revoke asks the sign-in server to end a refresh token. It returns nil only when it answered 200.
// The error says why not, in a form to put in a sentence, and never holds the token.
func Revoke(ctx context.Context, c Doer, refreshToken credential.Secret) error
```

Uses `post` (so the token is a request secret and the response is secret) and `without`. An OAuth error body gives `the sign-in server refused: <name>`, sanitized; another status than 200 gives `the sign-in server answered <status>`; a transport error is passed on.

- [ ] **Step 1: Write the failing tests** (with a `httptest` server and a real `api.Client` with `--debug` writer, as the other tests of the package do).
```go
func TestRevoke(t *testing.T) // POST /oauth2/revoke, form exactly token, token_type_hint=refresh_token, client_id=wink-cli; no Authorization header; 200 → nil
func TestRevokeRefused(t *testing.T) // 401 {"error":"invalid_client","error_description":"<the token>"}; 400; 403 HTML; 204; 500; 503; 302 to /login (server records no GET /login):
  // each an error, and neither the error nor the debug trace holds the token
func TestRevokeUnreachable(t *testing.T) // closed server: an error
```
- [ ] **Step 2:** `go test ./internal/auth/` — Expected: FAIL, `undefined: Revoke`.
- [ ] **Step 3:** Implement `Revoke`.
- [ ] **Step 4:** `go test ./internal/auth/` — Expected: ok.
- [ ] **Step 5:** Commit `feat: revoke a refresh token`.

### Task 3: wink auth logout

**Files:** Create `internal/cmd/logout.go`; Modify `internal/cmd/auth.go` (add the command, group Short "Sign in, check who you are, and sign out"); Test `internal/cmd/logout_test.go`

**Interfaces — Consumes:** `Store.End`, `auth.Revoke`. **Produces:**
```go
func newLogoutCommand(info version.Info, s *session) *cobra.Command // annotated settingsFile; flag --all
type logoutResult struct { // json: profile, signedOut, revoked, error (omitempty)
	Profile string; SignedOut, Revoked bool; Error string }
const revokeLimit = 10 * time.Second
// test helpers, used by Tasks 4 and 5:
func authEnv(t *testing.T, server, profiles string) map[string]string          // config + WINK_*_HOST = server
func keep(t *testing.T, env map[string]string, id string, l credential.Login) // saves with testKeyring
func authRun(ctx context.Context, terminal bool, env map[string]string, args ...string) outcome // "wink auth …"
```

Order: refuse `--env`, `--account`, and `--all` with `--profile`; `output.Check`; then act. One profile: `config.Selected`; `--all`: `File.Names()`. Per profile: `End` with a function that revokes through `apiOptions(cmd, info, login.Hosts)` (Tokens `api.NoToken`, Timeout `min(--timeout, revokeLimit)`); then reload the config and, if the profile now has another non-empty id, do it again (at most 3 rounds, merging: signedOut if any removed, revoked only if all removed logins were revoked). Result is rendered, then any failure returned as `clierr.General` titled "Logout failed", with `Store.Remains`.

Lines (one profile): `Signed out of profile "p".`, `Profile "p" was not signed in.`, `The login of profile "p" could not be removed.` With `--all`, no line (a table). Warnings on stderr:
- `Warning: the sign-in server did not revoke the token of profile "p" (<why>), so this was local only. A copy of it stays usable until it expires.`
- no refresh token: `Warning: the login of profile "p" has no refresh token to revoke: its access token stays usable until it expires.`
- unreadable: `Warning: the login of profile "p" could not be read, so its token was not revoked (<why>).`

Ctrl-C: during the request, the login is removed and one profile exits 0; with `--all` and profiles still to do, they are left and the exit is 1 "cancelled".

- [ ] **Step 1: Write the failing tests.**
```go
func TestLogout(t *testing.T)           // 200: exit 0, revoked true, file and key gone, config file unchanged, no secret in output with --debug
func TestLogoutNotRevoked(t *testing.T) // table: 401 echoing the token, 302, 500, server closed, slow with --timeout 50ms: exit 0, revoked false, signedOut true, the warning
func TestLogoutUsesTheLoginsServer(t *testing.T) // WINK_IAM_HOST points at a second server: only the login's own server is called
func TestLogoutNotSignedIn(t *testing.T) // empty config: exit 0, signedOut false, no error, no request, testKeyring untouched; unknown --profile exit 2
func TestLogoutWithoutRefreshToken(t *testing.T) // client_credentials: nothing sent, the warning
func TestLogoutUnreadable(t *testing.T)  // damaged file: removed, warning, exit 0
func TestLogoutKeychainFails(t *testing.T) // exit 1, stdout result has signedOut true and error naming the keychain
func TestLogoutAll(t *testing.T)         // three profiles, one signed out: JSON list in name order; one failing does not stop the rest, exit 1
func TestLogoutRefuses(t *testing.T)     // --all --profile; --env; --account; --jq '['; --template '{{': exit 2, login still there, nothing sent
func TestLogoutInterrupted(t *testing.T) // the handler cancels the context: removed, exit 0, revoked false; with --all: others kept, exit 1
func TestLogoutAfterANewLogin(t *testing.T) // the handler saves a new login under a new id and repoints the profile: both gone
func TestLogoutDuringARefresh(t *testing.T) // a token endpoint that blocks while logout is waiting: the token revoked is the one the refresh brought
```
- [ ] **Step 2:** `go test ./internal/cmd/ -run Logout` — Expected: FAIL, `unknown command "logout"`.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test -race ./internal/cmd/` — Expected: ok.
- [ ] **Step 5:** Commit `feat: add wink auth logout`.

### Task 4: wink auth token

**Files:** Create `internal/cmd/token.go`; Modify `internal/cmd/auth.go`; Test `internal/cmd/token_test.go`

**Interfaces — Consumes:** `auth.NewSource`, Task 3's test helpers. **Produces:** `func newTokenCommand(info version.Info, s *session) *cobra.Command // flag --force`

Order: refuse `--output`, `--jq`, `--template`, `--columns`, `--account`; terminal on stdout without `--force` is `clierr.Usagef("wink does not print a token to a terminal: redirect it, or pass --force")`; then `config.Resolve`, the store, `Source.Token`. Load again: if that token is the stored one and its expiry is not after now, exit 3 `the login has expired: run "wink auth login"` (with `--profile p` when given). Print with `fmt.Fprintln`, returning the write error.

- [ ] **Step 1: Write the failing tests.**
```go
func TestToken(t *testing.T)          // stdout == token+"\n" exactly, also with WINK_OUTPUT=json and a profile output: yaml; nothing sent for a fresh token
func TestTokenRefreshes(t *testing.T) // expiring login: the new token is printed and saved; --debug shows neither token
func TestTokenRefreshFails(t *testing.T) // still valid: old token, warning, exit 0; expired: 500 → exit 7, closed server → 1, 429 → 6, invalid_grant → 3; stdout empty
func TestTokenExpired(t *testing.T)   // no refresh token, expired: exit 3, stdout empty; --profile p appears in the advice
func TestTokenOnATerminal(t *testing.T) // exit 2, nothing sent even for an expiring login; --force prints
func TestTokenRefuses(t *testing.T)   // -o json, --jq ., --template x, --columns a, --account x: exit 2; not logged in: exit 3
func TestTokenCannotBeWritten(t *testing.T) // fullDisk{} as stdout: non-zero exit
```
- [ ] **Step 2:** `go test ./internal/cmd/ -run Token` — Expected: FAIL, `unknown command "token"`.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test -race ./internal/cmd/` — Expected: ok.
- [ ] **Step 5:** Commit `feat: add wink auth token`.

### Task 5: wink auth status

**Files:** Create `internal/cmd/status.go`; Modify `internal/cmd/auth.go`; Test `internal/cmd/status_test.go`

**Interfaces — Consumes:** `Store.Load`, `Store.Stored`, `Store.Protection`, `auth.NewSource`, `auth.IdentityOf`, `profilePath`. **Produces:**
```go
func newStatusCommand(info version.Info, s *session) *cobra.Command // annotated settingsFile; flag --all
type authStatus struct // json: profile, env, issuer, state, userId, username, name, type, scopes, expiresAt, storage, error; all but profile, env, state are omitempty
```

State: `Load` fails with code 3 and `!Stored` → `signed_out`; code 3 and stored → `rejected`; another code → `unchecked`. After `GET /api/profile`: success or 404 → `ok`; code 3 → `rejected`; else `unchecked`. Fields come from the login loaded after the call, or before it when there is none then; `storage` as read before. Advice for 3: `run "wink auth login"`, with `--profile p` when given; in another environment than the profile's, `profile "p" is for <env>: use a profile for <env>`. A cancelled context returns the cancellation and prints nothing.

`--all`: each of `File.Names()`, resolved with `WINK_ENV`, `WINK_PROFILE` and `WINK_ACCOUNT` read as empty. Refused: `--account`; with `--all` also `--profile`, `--env`. Exit: any `rejected` → 3; else the first `unchecked` by name, its code; else all `signed_out` → 3; else 0. The detail names the profiles concerned.

- [ ] **Step 1: Write the failing tests.**
```go
func TestStatus(t *testing.T)        // every field, 200 and 404 → ok; GET /api/profile with the stored token; no token in output with --debug
func TestStatusFails(t *testing.T)   // 401 → rejected 3; 403 → unchecked 4; 429 → 6; 500 → 7; closed server → 1; result on stdout and error on stderr each time
func TestStatusRefreshes(t *testing.T) // expiring login: expiresAt is the new one; invalid_grant: rejected, 3, fields from before, login gone
func TestStatusUnusable(t *testing.T)  // other servers and damaged → rejected 3; keychain fails → unchecked 1
func TestStatusSignedOut(t *testing.T) // only the error, exit 3, empty stdout, nothing sent; advice names --profile; another --env gives the profile advice
func TestStatusClientCredentials(t *testing.T) // type client_credentials, ok
func TestStatusAll(t *testing.T)     // mix: list in name order and each exit rule; WINK_ENV=staging and WINK_PROFILE ignored
func TestStatusRefuses(t *testing.T) // --account; --all --profile; --all --env: exit 2
```
- [ ] **Step 2:** `go test ./internal/cmd/ -run Status` — Expected: FAIL, `unknown command "status"`.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test -race ./internal/cmd/` — Expected: ok.
- [ ] **Step 5:** Commit `feat: add wink auth status`.

### Task 6: README

**Files:** Modify `README.md` (replace the "Planned:" list under the login section)

- [ ] **Step 1:** Replace "Planned:" with a short section showing `wink auth status [--all]`, `wink auth token [--force]` and `wink auth logout [--profile p | --all]`, saying: status's states and that an outage does not exit 3; token refuses a terminal; logout is local only until the platform supports revocation, exits 0 even when the server did not revoke (read `revoked`), and `--all` asks no confirmation.
- [ ] **Step 2:** `make ci` — Expected: exit 0, "No vulnerabilities found", every package at 80% or more.
- [ ] **Step 3:** Commit `docs: describe auth status, token and logout`.
