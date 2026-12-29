# Authentication

There are three ways to authenticate. When more than one is present, `WINK_TOKEN` comes first, then a machine client from the environment, then the stored login of the profile. `wink auth status` says which is in use.

| Method | For | How |
|---|---|---|
| Device flow ([RFC 8628](https://datatracker.ietf.org/doc/html/rfc8628)) | people, and agents on a developer machine | `wink auth login` |
| Machine client (`client_credentials`) | CI and unattended agents | `WINK_CLIENT_ID` and `WINK_CLIENT_SECRET` |
| Pre-issued token | anything that already holds a bearer token | `WINK_TOKEN` |

## Device flow

```bash
wink auth login
wink auth login --env staging   # on a profile not yet used for another environment
```

wink shows a code and an address, opens your browser and waits for you to approve. An access token lasts one hour, and wink refreshes the login by itself when a command calls the platform.

- `--no-browser` leaves the browser alone.
- `--scopes booking.read,inventory.read` asks for less than everything.
- When standard error is not a terminal, as for an agent, wink writes one JSON line there (`user_code`, `verification_uri`, `verification_uri_complete`, `expires_in`) to pass on to a person, and waits.

## Machine clients

A machine client acts as the user who created the application, and is limited to the accounts that user manages and to the scopes picked for the application. Create the application under **My Account → Applications**, from a user whose access is no wider than the job needs.

```bash
# nothing is stored: each command takes the credential from the environment
export WINK_CLIENT_ID=… WINK_CLIENT_SECRET=…
wink api /api/profile

# or keep the client in a profile; the secret is read from standard input, never from a flag
wink auth login --client-credentials --client-id "$ID" --client-secret-stdin <<<"$SECRET"
```

A machine client's tokens last 8 hours and wink mints new ones as needed. A token that is still good is kept between runs in the credential store. Where there is no keychain, that is a plain `0600` file; on Windows a plain file is protected only by the permissions of its directory.

## WINK_TOKEN

```bash
WINK_TOKEN=… wink api /api/profile
```

The token is sent as given: it is not refreshed or stored, and wink does not know when it ends.

A credential of the environment is sent only to the hosts of Wink's own environments, unless `WINK_ALLOW_CUSTOM_HOSTS=true` says otherwise.

## Where a login is kept

Each profile's login is a file encrypted with a key that is in the OS keychain (macOS Keychain, Windows Credential Manager or Linux Secret Service). Where there is no keychain at all, as on a headless Linux machine or in a container, the login is saved in an unencrypted `0600` file with a warning (on Windows, only the permissions of the directory protect it). Do not share a config directory between machines or containers.

## Checking and ending a login

```bash
wink auth status          # who you are, and whether the platform accepts the login
wink auth status --all    # every profile
curl -H "Authorization: Bearer $(wink auth token)" https://api.wink.travel/api/profile
wink auth logout          # or --profile <name>, or --all
```

Anyone who has the access token can act as you until it expires.

`logout` deletes the stored login and asks the sign-in server to revoke the refresh token, so that a copy of it can no longer be used. An access token issued before that, for example one printed by `wink auth token`, stays usable until it expires, also when `revoked` is true. When the server does not confirm the revocation, signing out is local only and a copy of either token stays usable until it expires.

A stored machine client has no refresh token to revoke: `logout` removes it and its secret from this computer only, and its access token stays usable until it expires. `logout` does not end a credential of the environment. To end a machine client, delete its application.

All options: [`wink auth`](commands/wink_auth.md#wink-auth).
