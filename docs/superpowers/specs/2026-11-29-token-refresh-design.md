# Token refresh (#7): design

Status: approved 2026-11-29. Issue: https://github.com/wink-travel/cli/issues/7

## Intent
Access tokens last an hour and refresh tokens rotate. Agents run several `wink` processes at once; if two refresh together, the second presents a spent token and the person is logged out. Refreshing is therefore invisible and serialised across processes.

Goals: #7's scope and acceptance criteria.
Non-goals: `auth status|token|logout` (#8); client credentials and `WINK_TOKEN` (#9); a command that calls the platform (#8, #11). No command uses a stored token yet, so nothing changes on the command line until one does.
Anti-goals: a refresh token spent twice by wink; a login lost because wink gave up half way; a token in output, traces or errors.

## Approaches
- **Chosen:** a refreshing `api.TokenSource` in `internal/auth`, over the credential store's `Update` (read, change and write under the profile's lock).
- Rejected: a refresh daemon. Far more machinery for the same guarantee.
- Rejected: locking inside the HTTP client. It would mix login storage into it.

## When
- Before a request, when the access token expires within 60 seconds.
- On a `401`, once, then the request is sent once more (the client already does this).
- Under the lock the login is read again. If another process has left a newer token that does not itself need refreshing (after a `401`: any token other than the rejected one), it is used and nothing is sent.
- A login without a refresh token is used as it is.

## The exchange
`POST {iam}/oauth2/token`, form encoded: `grant_type=refresh_token`, `refresh_token`, `client_id=wink-cli`. No secret. Only against the hosts the login was made against.

The new login is saved atomically before its access token is used. What the answer leaves out (refresh token, scope) is kept from the old login.

## Interrupts and time limits
- Ctrl-C and `--timeout` stop the wait for the lock, which they cannot today.
- Once the request is sent, neither abandons it: the exchange and the save have their own limit of 30 seconds. Giving up could lose the rotated token.
- (Our call) Nothing is sent when it is already certain that the result could not be saved.

## Failures
- `invalid_grant`: the login and its key are removed under the same lock, and wink exits 3 with "run `wink auth login`".
- Any other failure keeps the login. If the old access token is still valid, and was not rejected, it is used; otherwise the failure is reported.
- A new token that cannot be saved is not used, and the error says that logging in again may be needed.

## Known limit
If the server rotates the token but its answer is lost, or the process is killed before saving, the stored token is spent and the next refresh asks for a new login. Only the platform could change that.

## Testing
Tests first, against a fake authorization server that rejects a reused refresh token: proactive refresh, refresh after a `401`, `invalid_grant`, each failure above, and no token in any output. A concurrency test runs several real processes against one stored login and every request succeeds. No real keychain and no wink.travel server.

## Also
README: access tokens refresh by themselves (the login line that says otherwise is updated).

## Left to the builder
Package layout, type names, message wording, how commands obtain the source.
