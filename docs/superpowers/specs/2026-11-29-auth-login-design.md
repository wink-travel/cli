# wink auth login (#5): design

Status: approved 2026-11-29. Issue: https://github.com/wink-travel/cli/issues/5

## Intent
People and agents sign in with the OAuth 2.0 device flow (RFC 8628): wink shows a code, a person approves it in a browser, wink keeps the login.

Goals: #5's scope and acceptance criteria.
Non-goals: refreshing (#7), so a login is usable for an hour until then; `auth status|token|logout` and revocation (#8); client credentials and `WINK_TOKEN` (#9); choosing an account (#10).
Anti-goals: a token or device code in output, traces or errors; one environment's login replacing another's; a profile changed by a login that did not succeed.

## Approaches
- **Chosen:** our own flow on `internal/api` (#3), so redaction, redirects, timeouts and errors are the same as everywhere.
- Rejected: `golang.org/x/oauth2`. It sends its own requests and its errors can carry the raw response.

For remembered consent, **chosen:** open the link as #5 says and make the identity plain. Rejected: opening the plain address so that the code is typed; also asking the platform to always require consent.

For custom hosts, **chosen:** a deliberate opt-in. Rejected: only showing the hosts; allowing them silently.

## Command
`wink auth login [--scopes a,b] [--no-browser] [--insecure-storage] [--allow-custom-hosts]`, with the global `--profile`, `--env`, `--timeout`, `--debug` and output flags.

## Profile and environment
The profile is chosen as in #2 and must exist (`default` always does). The environment is `--env`, then `WINK_ENV`, then the profile's, then `prod`.

When it differs from the profile's environment (its `env`, or `prod` when unset):
- (Our call) Only `--env` can claim a profile. A differing `WINK_ENV` alone is exit 2, so that a variable left in a shell does not turn a profile into another environment for good.
- A profile that is **unused** — no `env`, `account` or host stored, and no login — takes the environment, which is saved with the login.
- Otherwise exit 2, showing the commands that create a profile for that environment and log in to it.

The login records the resolved `api`, `integrations` and `iam` hosts, host overrides included. A new login replaces the profile's old one only when that was made against the same three hosts; otherwise exit 2, naming the way out (another profile, or delete this one). (Our call) Hosts given only by environment variable are used and recorded but not saved to the profile, and wink says that later commands need them too.

`config.yaml` and the profile's stored login do not change until tokens have arrived. (Our call) Then the login is saved first, under a new id, and only then is the profile pointed at it; the login it replaces is removed last, so a failure never loses the old one. If the profile cannot be written, or has meanwhile been deleted, re-created or changed so that the rule above refuses it, the new login is removed again and the command fails. A stored login that cannot be read, and so cannot be checked, is not replaced: wink says how to remove it.

**Custom hosts.** When the resolved `iam` host is that of a preset (`prod`, `staging` or `local`) and `api` or `integrations` is not that preset's, a token from a Wink server would go elsewhere: exit 2, naming the hosts, unless `--allow-custom-hosts` is given.

Before asking for a code, wink checks that a login can be saved, so that nobody approves a login that must then be thrown away: that `config.yaml` can be written, and a trial entry in the keychain and the credentials directory, which it removes. A failing keychain stops here (#6's rules).

## Flow
1. `POST {iam}/oauth2/device_authorization`, form encoded: `client_id=wink-cli`, `scope`.
2. Show the code (below).
3. `POST {iam}/oauth2/token` with the `device_code` grant, every `interval` seconds (5 when the server names none), until `expires_in` runs out.

Polling answers: `authorization_pending` continues; `slow_down` adds 5s; `access_denied` and `invalid_grant` exit 3; `expired_token`, or running out of time, exits 3 and suggests running the command again. Any other OAuth error exits 1 with its name and description. A 429, a 5xx or no answer is passed over: wink keeps polling until the code expires. A device code works only once, so after a poll whose answer never arrived whole, a later `access_denied` or `invalid_grant` says that the approval may have gone through and to run the command again, not that it was denied.

**Scopes.** By default `<section>.read`, `.write` and `.remove` for `account`, `inventory`, `booking`, `marketing`, `content`, `analytics`, `integrations`, `payment`, `accounting`. `--scopes` replaces the list; the server judges the names. `openid` is removed with a warning, and an empty list is exit 2.

**Verification address.** `verification_uri` and `verification_uri_complete` must be on the `iam` server (same scheme, host and port); anything else is an error, so that a bad answer cannot send a person elsewhere.

## Showing the code and opening a browser
wink is **interactive** when stderr is a terminal.
- Interactive: when wink opens a browser, it says so, shows the code, and gives the address and code to use if the browser does not open (the browser itself is not asked for the code). Otherwise: the address and code, plainly. On stderr.
- Not interactive: one JSON line on stderr with `user_code`, `verification_uri`, `verification_uri_complete` and `expires_in`, for an agent to relay. wink then waits.
- The browser opens `verification_uri_complete` only when interactive, without `--no-browser`, and `BROWSER` is not set to an empty value. A non-empty `BROWSER` names the program; otherwise the system opener is used. No shell is involved. A browser that cannot be opened is mentioned and the login goes on.

## After approval
1. Save the login (#6): both tokens, expiry, granted scopes, hosts, kind `device`.
2. `GET {api}/api/profile` with the new token, to confirm it works. A 404 means the token was accepted and the user has no profile record. Any other failure exits with that error and says that the login was saved: refused (401, 403) or only unchecked (anything else).
3. Print to stdout who is logged in: username and full name (from the access token's claims, for display only), profile, environment, granted scopes, expiry and where it is kept (`keychain` or `file`). Text and the other formats follow #4. No token is printed.

**Remembered consent.** The platform approves a later device request without asking, so the browser's signed-in user is who the profile gets. wink therefore names the user plainly on stderr as soon as the tokens are saved (the text result then leaves the name out when both streams are the terminal), and when the profile already had a login of a different user (by the token's `user_id`), warns of the change and that the profile's `account` setting was kept.

## Ctrl-C
The first interrupt cancels the work in progress and exits 1; a second one ends the process at once. Programs wink starts (the keychain tool, the browser) are in their own process groups, so the terminal's interrupt does not reach them. Tokens that have already arrived are kept. This applies to every command. For login: before tokens arrive it says the login was cancelled; saving the login and the profile is not interrupted by the first; during `/api/profile` it says that the login was saved.

## Errors and secrets
The device code, user's tokens and refresh token never appear in output, traces or errors, also when the server repeats them. Server text is sanitized (#4).

## Also
README "Authentication" says how to log in, and that a login lasts an hour until refreshing exists.

## Left to the builder
Package layout, type names, message wording.

## Testing
Tests first, against a fake authorization server: every polling answer; `openid` never sent; the environment rule; nothing changed after a failed or cancelled login; both ways of showing the code; the browser conditions (nothing is really opened); no token or device code in any output, trace or error; a fake keychain only. The acceptance login against staging is run by a person.
