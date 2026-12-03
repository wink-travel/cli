# Four small bugs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix #37 (rate limit exits 6/7), #39 (bad output options refused before a login is saved), #40 (advice names the profile), #45 (a gateway failure on a write says it may have happened).

**Architecture:** Four independent edits in existing code, one commit each: `internal/auth/device.go`, `internal/cmd/login.go`, `internal/cmd/platform.go` (a wrapping token source), `internal/cmd/api.go` (`unfinishedWrite`).

**Tech Stack:** Go 1.26. Toolchain: `export PATH=/opt/homebrew/bin:$PATH` and `GOPATH=$HOME/go`; `make ci`.

**Spec:** docs/superpowers/specs/2026-12-03-small-bugs-design.md

## Global Constraints

- Public repo: obvious fakes only, English only; no test reaches a real keychain, a browser or a wink.travel server.
- Functions under 50 lines, files under 400, coverage at least 80% per package. A message never quotes a server body or a value.
- Every fix starts with a test that is run and seen failing for the right reason.
- Commit trailer: `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. One commit per task, conventional style, ending in the issue number, for example `(#37)`.

## Review Focus

- A 400 with an `error` field on the device-code request still exits 1 (only 429 and 5xx change). Task 1.
- A bad `--jq` or `--template` on `auth login` stores nothing and sends nothing to the sign-in server; `--columns` and `--output` bad values are checked too. Task 2.
- The wrapper of Task 3 changes only the advice: the error code stays 3, an error that is not about a missing login is returned as it is, and a successful token passes through untouched; `Refresh` is wrapped too. Task 3.
- The advice names `--profile` only when the command line named it (a `WINK_PROFILE` variable does not add it). Task 3.
- A 502 or 504 answered to a GET or HEAD gets no warning; a 500 or 503 to a write gets none; an answer that carries a body with a secret-like word shows none of it. Task 4.

---

### Task 1: #37, a rate-limited sign-in server

**Files:** Modify `internal/auth/device.go` (`RequestCode`), `internal/auth/device_test.go`.

**Interfaces:** Produces nothing new: only the condition in `RequestCode` changes. Consumes the `fake(t, replies...)` helper and `reply` type of `device_test.go`.

- [ ] **Step 1: Write the failing tests** in `device_test.go` (read `TestRequestCodeRefuses` first for the helper's shape): a `429` with body `{"error":"Too Many Requests"}` makes `RequestCode` return an error whose `clierr.CodeOf` is `clierr.RateLimited`; a `500`, `502` and `503` with an `error` body give `clierr.ServerError`; a `400` with `{"error":"invalid_scope"}` still gives `clierr.General` and its detail names `invalid_scope`.
- [ ] **Step 2: Run** `go test ./internal/auth -run RequestCode`. Expected: the 429 and 5xx cases FAIL (exit code is General).
- [ ] **Step 3: Implement**: in `RequestCode`, take the OAuth-refusal branch only when `response.Status` is not 429 and below 500; otherwise fall through to `if err != nil { return Code{}, err }`. A short comment says why.
- [ ] **Step 4: Run** `go test ./internal/auth ./internal/cmd -run 'RequestCode|Login'`. Expected: PASS.
- [ ] **Step 5: Commit** `fix: a rate-limited or failing sign-in server exits 6 or 7 (#37)`.

### Task 2: #39, check the output options before a login

**Files:** Modify `internal/cmd/login.go` (`prepare`), `internal/cmd/login_test.go` (or a new `login_output_test.go`).

**Interfaces:** Consumes `output.Check(o output.Options) error` and `(*session).options(cmd) output.Options`; the test helpers `newPlatform`, `login(ctx, terminal, env, args...)`, `storedLogin`, `snapshot` of `login_test.go`.

- [ ] **Step 1: Write the failing tests**: `wink auth login` with `--jq '.['`, with `--template '{{'`, and with a bad `--output` value each exit 2, send no request to the fake sign-in server (the platform fake counts them), and leave `snapshot(t, env)` equal to what it was before (nothing stored, no config change). Also run each of `auth logout`, `auth status` and `account select` with a bad `--jq` against an existing login and assert exit 2 and an unchanged snapshot; if any of them changes something first, add it to this task's fix.
- [ ] **Step 2: Run** them. Expected: the `auth login` cases FAIL (exit 2 only after the login was saved).
- [ ] **Step 3: Implement**: call `output.Check(l.session.options(l.cmd))` at the top of `prepare`, before `refuseFlags`.
- [ ] **Step 4: Run** `go test ./internal/cmd`. Expected: PASS.
- [ ] **Step 5: Commit** `fix: refuse bad output options before a login is made (#39)`.

### Task 3: #40, advice that names the profile

**Files:** Create `internal/cmd/advised_token.go`, `internal/cmd/advised_token_test.go`. Modify `internal/cmd/platform.go` (`platformFrom`).

**Interfaces:**
- Consumes: `api.TokenSource`; `(*session).adviceFor(cmd, store, settings) profileAdvice` and `profileAdvice.explained(ctx, err) error` (`advice.go`).
- Produces: `type advisedSource struct { api.TokenSource; advice profileAdvice }` with `Token(ctx)` and `Refresh(ctx, rejected)` that return what the wrapped source returns, passing a non-nil error through `advice.explained(ctx, err)`. `platformFrom` sets `options.Tokens` to it.

- [ ] **Step 1: Write the failing tests** (use the helpers of `auth_advice_test.go`, which already set up a profile `ci`): for a profile with no login, `account list --profile ci`, `api /api/x --profile ci` and a resource command (`webhooks list --profile ci`) each exit 3 with the advice `run "wink auth login --profile ci"`; without `--profile` (and with `WINK_PROFILE=ci`) the advice is plain `run "wink auth login"`; an expired login and an ended login are worded as `auth token` words them; an error that is not an auth error is returned unchanged (unit test of `advisedSource` with a stub source).
- [ ] **Step 2: Run** them. Expected: FAIL (the plain message).
- [ ] **Step 3: Implement** the wrapper and use it in `platformFrom`. Then `grep` the remaining "wink auth login" messages (`auth/source.go`, `auth/poll.go`, `credential/store.go`, `config/resolve.go`): each is either rewritten by `explained` already (the strings it replaces) or is shown only after a login attempt on the same command line; add a test for any that reaches a person without the profile, or write one line in this task's commit message saying why it stays.
- [ ] **Step 4: Run** `go test ./internal/cmd`. Expected: PASS, including the older advice tests.
- [ ] **Step 5: Commit** `fix: name the profile in the not-logged-in advice of every command (#40)`.

### Task 4: #45, a gateway failure on a write

**Files:** Modify `internal/cmd/api.go` (`unfinishedWrite`), `internal/cmd/api_review3_test.go` or a new `internal/cmd/api_gateway_test.go`, `README.md` (one line where `wink api` exit 7 or "may have reached the platform" is described, if any).

**Interfaces:** Consumes `clierr.Error.Status` (the HTTP status of the answer) and `api.MayHaveArrived`.

- [ ] **Step 1: Write the failing tests** with the fake of `api_test.go` answering the given status: for `-X POST`, `PUT`, `PATCH` and `DELETE` a `502` and a `504` exit 7 and stderr holds "may have reached the platform"; `500` and `503` exit 7 without it; `GET` and `HEAD` with 502 or 504 without it; a generated resource command (a POST one) with 502 has the warning; a body of the answer such as `{"detail":"secret internals"}` is not shown any more than before. (Retries: the fake may be asked several times; set the timeout flags as the neighbouring tests do.)
- [ ] **Step 2: Run** them. Expected: the 502/504 write cases FAIL.
- [ ] **Step 3: Implement**: in `unfinishedWrite`, also warn when the error is a `*clierr.Error` whose `Status` is 502 or 504, for a method other than GET and HEAD; keep the existing handling for no answer. The rule (a gateway answered for the platform, which may have carried the write out; 500 and 503 are the platform's own answers) is the function's comment.
- [ ] **Step 4: Run** `make ci`. Expected: lint, vet, race tests, drift check and govulncheck pass; coverage of each package at least 80% (`cmd/wink` as before).
- [ ] **Step 5: Commit** `fix: a gateway failure on a write says it may have been carried out (#45)`.
