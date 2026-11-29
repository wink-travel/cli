# Secure credential storage (#6): design

Status: draft. Issue: https://github.com/wink-travel/cli/issues/6

## Intent
A refresh token lives for 30 days. It is protected by the operating system's keychain, kept apart per profile, and never printed or logged.

Goals: #6's scope and acceptance criteria, as far as they need no login command.
Non-goals: logging in (#5), refreshing (#7), `wink auth status|token|logout` and revocation (#8), client credentials and `WINK_TOKEN` (#9).
Anti-goals: a login used against other servers than it was made against; a token in an error, a trace, `config.yaml` or a plain file nobody agreed to.

No command stores a login yet, so tests against an in-memory keychain are the proof.

## Approaches
- **Chosen:** the keychain holds one random key per profile; the login is a file encrypted with that key.
- Rejected: the tokens themselves in the keychain, split into pieces. Entries are limited to about 2.5 KB on Windows, and writing several is not atomic, so an interrupted refresh could leave half a login. This is a departure from the wording of #6: the tokens are not literally in the keychain.

For a missing keychain, **chosen:** fall back to a plain file only where there is no keychain at all. Rejected: falling back on any keychain failure (a locked keychain would silently put a token in a plain file); only on request.

Library: `github.com/zalando/go-keyring`. `99designs/keyring` needs cgo on macOS, and wink is built without it.

## What is stored
A login: kind (`device` or `client_credentials`), access token, refresh token (may be empty), expiry, granted scopes, and the `api`, `integrations` and `iam` hosts it was made against. `WINK_TOKEN` is never stored.

- One file per profile, `credentials/<profile id>` beside `config.yaml`; the id is #2's random profile id. Directory `0700`, file `0600`, replaced atomically.
- The file says its format version and how it is protected: `keychain` (AES-256-GCM, a new random nonce per write, bound to the profile id and format version) or `none`.
- The key is 32 random bytes in the keychain, service `wink-cli`, account the profile id. It is created at the first save and removed with the login.

## Behaviour
- **Reading takes the profile id and the three resolved hosts.** Unless all three hosts equal the stored ones, or when there is no profile id, the answer is "not logged in". Nothing is deleted for a mismatch.
- **Saving a new login** chooses the protection: the keychain; a plain file if there is none, with a warning; a plain file without a warning on request (`WINK_INSECURE_STORAGE=1`, and `--insecure-storage` on `wink auth login` in #5). A keychain that exists and fails is an error that says so and names the request.
- **Updating a login** (#7) keeps its protection. Reading, changing and writing happen under one lock per profile, so parallel processes cannot overwrite each other.
- "No keychain at all" means an unsupported system, or Linux with no session bus or no Secret Service. Every other failure, a locked or refusing keychain included, is a failure.
- A keychain call that does not return within 30s is a failure, so that an unattended run cannot hang on a prompt.
- **Deleting** removes the file, then the key. A key that cannot be removed is reported; the login is gone either way.
- `wink config configurations delete` also deletes the profile's login. Failure to do so is a warning.

## Errors
- No login, no key for the file, or a file that cannot be decrypted or parsed: "not logged in", exit 3, saying to log in again where a file exists but is unusable.
- A keychain that fails: exit 1, naming the system's reason.
- No error, warning or printed form of a login holds a token or key. A login formats itself with its tokens blanked.

## Also
- The atomic, private file writing of `internal/config` moves to a package both use.
- README "Authentication" says where logins are kept and that other programs run by the same user can ask the macOS keychain for the key.

## Left to the builder
Package, type and file names, message wording.

## Testing
Tests first, against an in-memory keychain: the store contract; host binding; file modes; encryption (the file holds no token, a tampered or moved file is refused); each protection choice; parallel updates; no token in any error or printed value, nor in a `--debug` trace of a request that carries a stored token. The real keychains are not exercised by automated tests. Coverage stays at 80% or more.
