# wink auth status, token and logout (#8)

Date: 2026-11-30. Size: a project.

## Intent

Three everyday commands, as in `gh` and `gcloud`: see who you are signed in as, hand the access
token to another tool, and sign out. Logging in and refreshing already exist.

## Goals

- `wink auth status` says who a profile is signed in as and whether the platform still accepts it.
- `wink auth token` lets another tool reuse the session.
- `wink auth logout` removes the login, and revokes the refresh token on the server once the
  platform allows it, without needing a new release of `wink`.
- All three work for device logins and for client-credentials logins.

## Non-goals

- Creating client-credentials logins and `WINK_TOKEN` (#9). Tests construct such logins.
- Server changes (wink-travel/monorepo-java#1439).
- Rewording the existing "not logged in" messages (#40). New messages written here name the profile
  when `--profile` was given.
- Showing the selected account in `status` (that is `wink account current`).

## Anti-goals

- Saying a token was revoked when the sign-in server did not confirm it.
- A script that logs in again because the network was down.
- A token on screen, in a log, in `--debug` output or in an error without being asked for.

## Constraints

- Public repository: no secrets, test tokens are obvious fakes.
- No test reaches a real keychain, opens a browser or contacts a wink.travel server.
- English only. Output follows the output contract; exit codes are those of `clierr`.
- Coverage at least 80% per package, files under 400 lines, functions under 50.

## Today

- The platform's metadata lists `{issuer}/oauth2/revoke`, but no way for a client without a secret to
  use it. `wink-cli` has none, so revocation is refused until monorepo-java#1439 ships.
- `credential.Store` has `Load` (only for the hosts the login was made against), `Inspect` (any
  hosts), `Update` (under the profile's lock), `Delete` and `Protection`.
- `auth.Source` returns the access token and refreshes it 60 s before expiry. A login without a
  refresh token is returned as it is, even when expired.

## Approaches to logout

A script's `wink api` can refresh a login while another `wink` signs it out, which replaces the
refresh token.

- **A. Revoke and delete as one locked step (chosen).** Lock, read, revoke, delete, unlock. The
  token revoked is the live one, and a killed run leaves the login to try again. Other processes of
  that profile wait while the request is in flight, so it is capped at 10 s.
- **B. Delete first, then revoke.** Signing out never waits, but a killed run leaves the token valid
  on the server with the only copy gone.
- **C. Read, revoke, delete without one lock.** No store change, but a refresh in between leaves a
  live token while `wink` says it was revoked.

The user chose A. Before that, they chose to try revocation now and report the outcome, rather
than wait for #1439.

## wink auth logout

`wink auth logout [--profile <name> | --all]`

For each profile, in one step under its lock:

1. No stored login: succeed and say it was not signed in. Nothing is sent.
2. Read the login, whatever hosts it was made against.
3. If it has a refresh token, send `POST /oauth2/revoke` to **the login's own** sign-in server with
   `token`, `token_type_hint=refresh_token` and `client_id=wink-cli`. Not the profile's current
   host and not `WINK_IAM_HOST`.
4. Delete the login (and its key), however step 3 ended, also after Ctrl-C.

- Revoked means that server answered 200. Anything else (refusal, redirect, other status, network
  failure, time out) is "not revoked". A redirect is not followed.
- The request has at most 10 s, or `--timeout` when that is less.
- When not revoked, stderr says so and why, and that the token stays usable until it expires.
- A login that cannot be read (damaged, newer format, keychain unavailable) is still deleted, with
  a warning that it could not be revoked.
- A login without a refresh token (client credentials) has nothing to revoke: say that the access
  token stays valid until it expires.
- The config file is not changed: the profile keeps its environment and account.

Exit 0 when the local login is gone, revoked or not, including after Ctrl-C during the request.
Exit 1 when something could not be removed (saying what is left, as `Remains` does). Ctrl-C while
waiting for the lock removes nothing and exits 1.

Result: `{"profile", "signedOut", "revoked", "error"}`. `signedOut` is true when a stored login
was removed. With no login it is false and there is no `error`. When something could not be removed,
`error` says what, and `signedOut` says whether the login file is gone. The result is printed also
when the command then fails. (My call.)

If the profile was given a new login while this ran (an `auth login` finishing), logout reads the
config again and removes that one too, so it never reports signed out over a newer login. (My call.)

In text:

```
$ wink auth logout
Signed out of profile "default".
Warning: the sign-in server did not revoke the token (<why>), so this was local only.
A copy of it stays usable until it expires.
```

`--all` does every profile of the config file and returns a list. A failure does not stop the
others; the exit code is 1 if any failed. `--all` with `--profile` is a usage error.

`--env` and `--account` are usage errors: logout removes the profile's login, whatever the
environment. The output flags are checked before anything is deleted (`output.Check`).

## wink auth status

`wink auth status [--all]`

- Reads the login for the settings of the run (profile, environment, hosts), as other commands do.
- Calls `GET /api/profile` with it, refreshing as usual. 404 counts as accepted, as at login.
- Reports the login as it is after that call.

Result fields:

| field | content |
|---|---|
| `profile`, `env` | those of the run |
| `issuer` | the login's sign-in server |
| `state` | `ok`, `rejected`, `unchecked` or `signed_out` |
| `userId`, `username`, `name` | from the token's claims |
| `type` | `device` or `client_credentials` |
| `scopes` | granted scopes |
| `expiresAt` | RFC 3339, UTC |
| `storage` | `keychain` or `file` |

`rejected` means there is a login that does not work: the platform answered 401, the sign-in server
ended it, or this run cannot use it (made against other servers, or damaged). `signed_out` means no
login is stored. A keychain failure is `unchecked`. A field that cannot be known is left out. When
the check itself ends the login (the sign-in server no longer takes the refresh token), the fields
are those read before the call. A result that is not `ok` carries `error`. (My calls.)

Exit codes. A rejected login (401, a login that has ended, or none) exits 3. Other failures keep
their own code (403: 4, 429: 6, 5xx: 7, network: 1), and the state is `unchecked`. This departs
from the issue's "a failure exits 3", so that scripts do not log in again over an outage.

With a stored login, the result is printed even when the check fails, and the error follows on
stderr. With no login, only the error, which says how to log in.

`--all` lists every profile of the config file, each with its own environment; `WINK_ENV` and
`WINK_PROFILE` are not applied, the host variables are. Profiles without a login are listed as
`signed_out`. It exits 3 if any login is rejected; otherwise with the code of the first failed
check (by profile name); otherwise 3 if no profile is signed in; otherwise 0. `--all` with
`--profile` or `--env` is a usage error. `--account` is a usage error.

## wink auth token

`wink auth token [--force]`

- Prints the access token and a newline to stdout, and nothing else there.
- Refreshes first when needed. When a refresh fails but the token has not expired, it is printed
  with a warning on stderr, as other commands behave.
- Never prints an expired token. An expired login with nothing to refresh it with, or one the
  sign-in server has ended, exits 3. When the refresh fails for another reason (network, 5xx, rate
  limit), the failure keeps its own exit code, so a script does not log in again over an outage.
- Refuses when stdout is a terminal, unless `--force`: usage error, before the login is read or
  refreshed.
- `-o`, `--jq`, `--template`, `--columns` and `--account` are usage errors. A configured output
  format (`WINK_OUTPUT` or the profile's) is ignored.

## Client-credentials logins

Their tokens act as the user who created the application (#9, pinned by
wink-travel/monorepo-java#1441), so `status` checks them with `GET /api/profile` like any other.
This cannot be confirmed against the real platform before #9.

## Parts

- `internal/credential`: one new operation that reads the login of a profile (any hosts), hands it
  to a function and removes it, all under the lock. It reports whether there was a login and whether
  it was removed. `status` also needs to tell "no login" from "a login this run cannot use".
- `internal/auth`: the revocation request, beside the refresh exchange.
- `internal/cmd`: one file for each command.
- `README.md`: move the three commands out of "Planned" and describe them, including that
  revocation is local only until the platform supports it.

## Testing

TDD against the fake sign-in server and keyring the tests already use: each exit code above; the
revocation request's server, path and form; every way it can fail; a logout racing a refresh; no
token in stderr or `--debug` output; client-credentials logins built by the tests.

Server-side revocation cannot be confirmed against the real server until monorepo-java#1439
ships. The pull request therefore says "Part of #8", and the issue stays open until then.

## Left to the builder

Names, file layout inside the packages and the wording of messages not quoted here.
