# Signing in with wink

Check first, sign in only when needed:

```bash
wink auth status
```

`status` calls the platform and reports a `state`: `ok`, `rejected` (log in again), `unchecked` (it could not tell, for example an outage) or `signed_out`. A rejected or missing login exits 3. Other failures keep their own exit code, so do not log in again just because the network was down.

## Credential order

When more than one is present, `WINK_TOKEN` comes first, then a machine client from the environment (`WINK_CLIENT_ID` and `WINK_CLIENT_SECRET`), then the stored login of the profile. `wink auth status` shows which one is in use.

## A person is present: device flow

```bash
wink auth login
wink auth login --env staging
wink auth login --no-browser
```

wink shows a code and an address and waits for the person to approve. When stderr is not a terminal, as it is for you, it writes one JSON line to stderr and keeps waiting:

```json
{"user_code":"ABCD-EFGH","verification_uri":"https://...","verification_uri_complete":"https://...","expires_in":600}
```

(Values above are illustrative.) Start the command in the background, read that line, and tell the person: "Open <verification_uri_complete> (or <verification_uri> and enter <user_code>) and approve". They have `expires_in` seconds. Then wait for the command to exit 0, and confirm with `wink auth status`. An access token lasts an hour; wink refreshes it by itself.

Check that the name wink prints after approval is the person you expect: a browser that is already signed in may approve without asking. `--scopes booking.read,inventory.read` asks for less than everything.

## Nobody is present: unattended

Pick one. Never put a secret in a flag, a file you commit, or a command line.

```bash
export WINK_CLIENT_ID=...
export WINK_CLIENT_SECRET=...
wink auth status
```

- **Machine client** (preferred for CI and scheduled jobs): the user creates an application in My Account, Applications, and gives you its id and secret as the environment variables `WINK_CLIENT_ID` and `WINK_CLIENT_SECRET` (the client id can also come from `--client-id`). Both must be set; one without the other is an error. To keep it in a profile, `wink auth login --client-credentials --client-secret-stdin` reads the secret from standard input.
- **Pre-issued token**: `WINK_TOKEN` holds a bearer token. wink sends it as given, does not refresh it, and cannot tell when it ends: a rejected one exits 3.

Environment credentials are sent only to Wink's own hosts. If you were told to use a test server (`WINK_API_HOST`, `WINK_IAM_HOST`, `WINK_INTEGRATIONS_HOST`), `WINK_ALLOW_CUSTOM_HOSTS=true` says that is intended; do not set it otherwise.

## Rules

- Never run `wink auth token` where its output reaches the transcript, a log or a file, and never echo `WINK_TOKEN`, `WINK_CLIENT_SECRET` or an `Authorization` header. Anyone with a token can act as the user until it expires.
- `wink auth logout` ends the stored login of the profile (`--profile <name>`, or `--all`). It does not end a credential of the environment. Do not log out unless asked.
- A profile has its own environment, account and login. `wink config configurations create staging --env staging` makes one; then pass `--profile staging` on later commands.
