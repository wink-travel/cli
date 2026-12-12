# Check WINK_ACCOUNT Only Where Used Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A command that does not use an account ignores an unusable `WINK_ACCOUNT` (#97).

**Architecture:** `config.Resolve` defers the variable's error into `Settings.AccountErr`; the code that asks for the account returns it. The per-command marks go away.

**Tech Stack:** Go, cobra.

**Spec:** `docs/superpowers/specs/2026-12-12-blank-account-variable-design.md`

## Global Constraints

- The error stays `WINK_ACCOUNT: the account is blank` (or `invalid account`), exit code 2.
- A bad `WINK_ACCOUNT` never falls back to the profile's account.
- A blank or unusable `--account` is still refused when settings are resolved.
- No new dependencies. Coverage stays at or above 80% (`make cover`).

## Review Focus

- A variable with control characters, not only spaces: ignored or refused exactly like a blank one.
- A usable `--account` with a blank variable: the flag wins and the command runs.
- `--env` for another environment with a blank variable: commands that use the account still report the variable.
- `auth login` with a blank variable: settings for a login resolve.
- An `{account}` path sent with your own `Authorization` header and a blank variable: the variable's error, nothing sent.

---

### Task 1: Defer the variable's error to where the account is used

**Files:**
- Modify: `internal/config/resolve.go`, `internal/cmd/account.go`, `internal/cmd/settings.go`, `internal/cmd/operations.go`, `internal/cmd/status.go`
- Test: `internal/config/resolve_test.go`, create `internal/cmd/account_variable_test.go`

**Interfaces:**
- Produces: `config.Settings.AccountErr error`: set only for an unusable `WINK_ACCOUNT`, and then `Account` is `""`.
- Removes: `config.Inputs.AccountGiven`, `accountAnnotation`, `accountNeverRead`, `accountFromArgument`, `accountGiven`.

- [ ] **Step 1: Write the failing config tests**

In `resolve_test.go`, remove the two `WINK_ACCOUNT` rows from `TestResolveRejects` and add:

```go
func TestResolveDefersAnUnusableAccountVariable(t *testing.T) {
	file := File{Profiles: map[string]Profile{"default": {ID: id1, Account: "of-profile"}}}
	for value, part := range map[string]string{"   ": "blank", "a\x01b": "invalid account"} {
		got, err := Resolve(file, Inputs{Getenv: env(map[string]string{"WINK_ACCOUNT": value})})
		if err != nil || got.Account != "" {
			t.Errorf("%q: %q, %v", value, got.Account, err)
		}
		wantUsage(t, got.AccountErr, "WINK_ACCOUNT", part)
	}
	got, err := Resolve(file, Inputs{Account: "flag", Getenv: env(map[string]string{"WINK_ACCOUNT": "   "})})
	if err != nil || got.Account != "flag" || got.AccountErr != nil {
		t.Errorf("flag: %+v, %v", got, err)
	}
}
```

- [ ] **Step 2: Write the failing command tests**

In `account_variable_test.go`, using `newAccounts`, `newEcho`, `plus`, `invokeWith`, `failsWith` and `refusedUnsent`, with `WINK_ACCOUNT` set to `"   "` and a profile account set:

- `TestCommandsWithoutAnAccountIgnoreTheVariable`, run for `"   "` and `"a\x01b"`: exit code 0 for `account list`, `auth status`, `auth token`, `version`, `commands`, `api /api/things --dry-run`; also `account current --account <hotelID>`.
- `TestCommandsThatUseTheAccountRefuseTheVariable`: exit 2 containing `WINK_ACCOUNT: the account is blank` for `account current` (with and without `--env staging`), `account get`, an account-scoped operation (`widgets widget list`), a dry run of it, `api /api/managing-entity/{account}/widget/list`, and that `api` call with `-H "Authorization: Bearer x"`. No request reaches the fake server.

Add a case in `login_rules` terms: `planLogin` with `Inputs` whose variable is blank returns no error.

- [ ] **Step 3: Run to verify they fail**

Run: `go test ./internal/config ./internal/cmd`
Expected: FAIL, `got.AccountErr undefined` in config and exit code 2 from `account list` in cmd.

- [ ] **Step 4: Implement**

- `resolve.go`: take `account` out of the `overrides` loop. Apply `in.accountVariable()` on its own; if it fails and its source is `WINK_ACCOUNT`, clear `p.Account` and set `AccountErr`; otherwise return the error.
- `account.go`: `accountID` returns `settings.AccountErr` first; `current` returns it before the "No account selected" answer; `get` with an argument sets `Account` to it and `AccountErr` to nil. Remove the two `Annotations`.
- Delete the marks in `settings.go` and `operations.go`, and `"WINK_ACCOUNT"` from the case in `ownSettings`.

- [ ] **Step 5: Run everything**

Run: `make ci`
Expected: PASS, including the existing #96 tests.

- [ ] **Step 6: Commit**

```bash
git add internal
git commit -m "fix(accounts): check WINK_ACCOUNT only where the account is used (#97)"
```
