# Non-interactive auth: machine clients and WINK_TOKEN (#9)

CI pipelines and unattended agents cannot approve a login in a browser. They need a credential that is
given, not approved.

## Credentials and their order

1. `WINK_TOKEN`: a bearer token used as given. No refresh, no storage, no look at when it ends.
2. `WINK_CLIENT_ID` + `WINK_CLIENT_SECRET`: a machine client. Tokens are minted at
   `POST {iam}/oauth2/token` (`grant_type=client_credentials`, `client_secret_basic`), last 8 hours and
   have no refresh token.
3. The stored login of the profile, as before. This includes a machine login made with
   `wink auth login --client-credentials`.

An empty `WINK_TOKEN` is unset. One of the two client variables without the other is a usage error: a job
meant to use a client must not fall back to another login unnoticed. `wink auth status` gains `source`
(`WINK_TOKEN`, `WINK_CLIENT_ID`, `profile`).

## Where the pieces are

- `auth.Mint` sends the client as a Basic header (id and secret form-encoded, RFC 6749 2.3.1) and nothing
  else in the body. The secret and the header are registered as request secrets, so `--debug` and every
  error blank them.
- `auth.StaticSource` is WINK_TOKEN. `auth.MachineSource` is the client of the environment: it keeps the
  token in memory and in the credential store under `auth.CacheID(hosts, clientID)` (a 32-hex id, so the
  store treats it like a profile's login), and mints a new one `refreshEarly` before the end and when the
  platform rejects one. The cache holds the client id and a token, never the secret. A cache that cannot
  be read or written costs only another mint, so it is written through a `Quiet` store: no warning at the
  start of every headless pipeline. Two processes that mint at once both get a token; nothing is spent.
- A stored machine login keeps `ClientID` and `ClientSecret` in the same (encrypted) record as a refresh
  token would be, since nothing else can mint the next token. `auth.Source` renews it with `Mint` where
  a device login is renewed with its refresh token. The record format is unchanged: both fields are
  additive and omitted when empty.
- `session.tokens` picks the source for `wink api`, resource commands, `auth token` and `auth status`.

## The secret

Never a flag value. `--client-secret-stdin` reads it from standard input; `WINK_CLIENT_SECRET` is the
alternative. It is not in `config.yaml`, not in debug output, and from the environment not on disk at all.

## Behavior to know about

- The token acts as the user who made the application, limited to the accounts that user manages. The
  README says so at the top of the CI section, `login --client-credentials` says so after it succeeds,
  and `auth login --help` says so.
- `--scopes` and `--no-browser` are refused with `--client-credentials`: the scopes are the application's.
- `auth login` and `auth logout` warn that a credential of the environment replaces the stored login.
- Logging out of a machine login removes the secret from this computer. The platform has no revocation of
  an access token, so it stays usable until it ends; the client is ended by deleting the application.
- A stored login belongs to the hosts it was made against; a credential of the environment does not, so it is
  sent only to the hosts of one of Wink's environments unless `WINK_ALLOW_CUSTOM_HOSTS=true`. A stray
  `WINK_IAM_HOST` therefore cannot collect a client secret or a token.
- The cache id includes the secret, so a rotated or wrong secret never takes a token cached for another.

## Not in this change

The nightly e2e workflow against staging (#24) uses this path but is its own issue; the guard test on the
platform side is wink-travel/monorepo-java#1441.
