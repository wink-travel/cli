# Transparent token refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** A stored login refreshes itself, safely across parallel `wink` processes (#7).

**Architecture:** `internal/auth` gets an `api.TokenSource` that does read → refresh → write inside `credential.Store.Update`, under the profile's file lock. The lock learns to be cancelled, and `Update` learns to leave a login alone or discard it.

**Tech Stack:** Go 1.26, the existing packages and `gofrs/flock`. No new dependencies.

**Spec:** docs/superpowers/specs/2026-11-29-token-refresh-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: test tokens are obvious fakes.
- No test reaches a real keychain or a wink.travel server: `httptest`, a fake keychain or plain files, an injected clock.
- Refresh when fewer than **60 seconds** remain. Exchange and save have **30 seconds** of their own. Client id `wink-cli`, no secret.
- Files under 400 lines, functions under 50. Coverage at least 80% per package. `make ci` green before review.
- Branch `feat/token-refresh`; conventional commits, signed.

## Review Focus
1. The refresh token or a new access token in an error, warning or `--debug` trace, also when the server echoes it (Task 3).
2. A 200 that is not usable (not JSON, no access token), or a 500: the stored login is unchanged (Task 3).
3. `--timeout` shorter than the sign-in server's answer: the new token is still saved (Task 4).
4. Ctrl-C while waiting for another process's lock ends the wait at once; a free lock is still taken after Ctrl-C, so cleanup keeps working (Task 1).
5. A server whose tokens live less than 60 seconds: one refresh per request, no loop (Task 4).

---

### Task 1: A wait for a lock can be cancelled
**Files:** Modify `internal/fsutil/lock.go`, `internal/credential/store.go`, `internal/config/store.go`; tests `internal/fsutil/file_test.go`.
**Produces:** `fsutil.Lock(ctx context.Context, path string, timeout time.Duration) (unlock func(), err error)`

A free lock is taken at once (`TryLock`) whatever `ctx` says; only the wait watches `ctx`. `credential`'s `lock(ctx, path)` returns `ctx.Err()` itself when `ctx` ended. `config.Update` passes `context.Background()`.

- [ ] Tests `TestLockWaitCanBeCancelled`: with the lock held, a `ctx` cancelled after 50ms and a timeout of 1m returns `errors.Is(err, context.Canceled)` within 5s. `TestAFreeLockIsTakenAfterCancel`: cancelled `ctx`, free lock, `err == nil`.
- [ ] Run `go test ./internal/fsutil`: fails to compile. Implement. Run `go test ./internal/...`: passes.
- [ ] Commit `feat: let a wait for a lock be cancelled`.

### Task 2: What an update of a login can decide
**Files:** Create `internal/credential/update.go` (move `Update` there) and `update_test.go`; modify `store.go` (share the removal body of `Delete`).
**Produces:**
- `var credential.ErrUnchanged error`: returned by `change`, nothing is written and `Update` returns the current login and `nil`.
- `func credential.Discard(reason error) error`: returned by `change`, the login, its temporaries and its key are removed under the same lock and `Update` returns `reason`. A removal that fails keeps `reason`'s exit code and says what is left (`Remains`).
- `func (*Store) CanSave(profileID string) error`: creates and removes `<id>-*.tmp` beside the login.

- [ ] Tests `TestUpdateUnchanged` (file bytes identical), `TestUpdateDiscards` (keychain and plain: no file, no key, `errors.Is(err, reason)`; with a failing keychain delete the code is still `clierr.AuthRequired`), `TestDiscardSurvivesCancel` (`ctx` cancelled inside `change`: still removed), `TestCanSave` (leaves nothing; fails on a read-only directory, skipped on Windows and as root).
- [ ] Fail, implement, pass. Commit `feat: let an update leave or discard a login`.

### Task 3: The refresh exchange
**Files:** Create `internal/auth/refresh.go`, `refresh_test.go`; modify `internal/auth/poll.go`.
**Consumes:** `post`, `oauthErrorOf`, `Tokens`, `Clock`.
**Produces:**
- `var errSpent error` (unexported): the server answered `invalid_grant` with a 4xx.
- `func exchange(ctx context.Context, c Doer, refreshToken credential.Secret, now time.Time) (Tokens, error)`
- `func parseTokens(response *api.Response, now time.Time) (Tokens, error)`, extracted from `polling.tokens`; `func without(err error, secret credential.Secret) error`, generalised from `polling.withoutCode`.

Form: exactly `grant_type=refresh_token`, `refresh_token`, `client_id=wink-cli`. Other OAuth errors: `clierr.General`, title `Refresh failed`, naming `error` and `error_description`.

- [ ] Tests `TestExchange` (form has 3 fields, no `Authorization`, expiry `now+expires_in`), `TestExchangeSpent`, `TestExchangeFailures` (`invalid_client`, 500, 200 `not json`, 200 without `access_token`: none is `errSpent`), `TestExchangeNeverShowsTheToken` (server echoes it in `error_description`; check `err.Error()` and a debug trace).
- [ ] Fail, implement, pass. Commit `feat: exchange a refresh token`.

### Task 4: The token source
**Files:** Create `internal/auth/source.go`, `source_test.go`.
**Consumes:** Tasks 1-3.
**Produces:**
```go
type SourceOptions struct {
	Store     *credential.Store
	ProfileID string
	// API is how to reach the sign-in server. Its Hosts are those the login must have been made against.
	API  api.Options
	Now  func() time.Time // defaults to time.Now
	Warn func(string)     // may be nil
}
func NewSource(options SourceOptions) *Source // implements api.TokenSource
```
`NewSource` builds its own client from `API` with `Tokens: api.NoToken{}` and `Timeout: 30s`, so the caller's `--timeout` cannot abandon an exchange. The exchange runs under `context.WithoutCancel(ctx)`.

Rules:
- `Token`: `Store.Load` (its error is returned). Without a refresh token, or with 60s or more left, return the access token. Otherwise renew.
- `Refresh(rejected)`: renew; `""` when there is no refresh token.
- Renew, inside `Update`: `ErrUnchanged` if (proactive) the token now has 60s or more, (after 401) it differs from `rejected`, or there is no refresh token. Then `CanSave`, then `exchange`. Empty refresh token or scopes in the answer keep the old ones. `errSpent` → `Discard` of `clierr.AuthRequired`, title `Not logged in`, detail `the login has ended: run "wink auth login"`.
- `ctx` ended by the time `Update` returns: return `ctx.Err()`; for a deadline met while waiting for the lock, a `clierr.General` saying another wink process was still refreshing the login.
- Proactive only: when nothing new was obtained, the error is not `AuthRequired`, and the old token has not expired, return it and `Warn`.
- Exchange succeeded but the save failed: no fallback; the error says logging in again may be needed.

- [ ] Tests, each against a fake AS that rotates and rejects reuse: `TestProactiveRefresh` (59s left refreshes, 60s does not; saved before returned), `TestRefreshAfter401` (through `api.Client.Do`, request sent twice), `TestAnotherProcessRefreshedFirst` (no exchange), `TestInvalidGrantLogsOut` (exit 3, "wink auth login", login gone), `TestFailureKeepsTheLogin` (500: valid token returned with a warning; expired or rejected: error), `TestNoRefreshToken`, `TestLeftOutFieldsAreKept`, `TestOtherHostsGetNoToken`, `TestShortTimeoutStillSaves` (`API.Timeout` 10ms, server waits 100ms), `TestCancelDuringExchangeStillSaves`, `TestUnsavableSendsNothing`, `TestShortLivedTokensDoNotLoop` (`expires_in` 30: one exchange per `Token` call).
- [ ] Fail, implement, pass. Commit `feat: refresh a stored login when it is needed`.

### Task 5: Many processes, and the README
**Files:** Create `internal/auth/concurrent_test.go`; modify `README.md`.

`TestManyProcessesShareOneLogin` re-runs the test binary 8 times (`os.Args[0] -test.run=^TestHelperProcess$`, selected by an environment variable). Each child opens the same plain-file store and sends one GET through `api.Client` with `NewSource`. The parent's server holds each child at a `/ready` gate until all 8 have arrived, rejects a reused refresh token with `invalid_grant`, and accepts only the newest access token. Two cases: a token about to expire, and a token the API rejects. Assert every child exits 0, exactly one exchange, no reuse.

- [ ] Write it; run `go test -race -count=5 -run ManyProcesses ./internal/auth`: passes.
- [ ] Prove it bites: temporarily make `fsutil.Lock` return without locking, run again, expect FAIL; restore.
- [ ] README: replace "A login lasts one hour for now" with: wink refreshes the login by itself when a command calls the platform (none does yet); a refresh that the server no longer accepts logs you out. Remove the planned bullet about refreshing. Keep `status|token|logout` planned.
- [ ] Run `make ci`; check coverage. Commit `test: refresh from many processes at once`.
