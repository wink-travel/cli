# Credential Storage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** Logins kept per profile, encrypted with a key in the OS keychain (#6).

**Architecture:** A new `internal/credential` package: a `Login`, its encryption, a small `Keyring` interface with system backends, and a `Store` that applies the protection rules. The private atomic file helpers of `internal/config` move to `internal/fsutil`.

**Tech Stack:** Go 1.26, AES-256-GCM from the standard library, `github.com/zalando/go-keyring` (newest that keeps `go 1.26`) on Linux and Windows, `/usr/bin/security` on macOS.

**Spec:** docs/superpowers/specs/2026-11-29-credential-storage-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: no secrets; test tokens are obvious fakes.
- **No test, and no step of this plan, may read, write or delete anything in a real keychain.** Backends are tested through injected functions.
- Keychain service `wink-cli`, account = the 32-hex-digit profile id. Keychain call limit 60s. Directory `0700`, files `0600`.
- Coverage at least 80% in each package. `make ci` green before review. Branch `feat/credential-storage`; conventional commits, signed.

## Review Focus
1. A token printed by accident: `%v`, `%+v`, `%#v`, `%s`, `json.Marshal` of a `Login` or its fields, every error (Task 2, 4).
2. A hostile or damaged input: profile id with `..` or slashes; a file moved to another profile, truncated, tampered, empty, huge version (Tasks 2, 4).
3. A locked, failing or hanging keychain: no plain file appears, from save or update, and the old login survives (Task 4).
4. Two processes saving a first login at once: one key, and what is on disk can be read (Task 4).
5. `security` behaviour: trailing newline, exit 44, a failed write that exits 0, the key never in the arguments (Task 3).

---

### Task 1: Shared private files
**Files:** Create `internal/fsutil/{file.go,busy.go,lock.go}` and tests (moved from `internal/config`). Modify `internal/config/{store.go,file.go}`; delete `internal/config/busy.go` and its test.
**Produces:** `ReplaceFile(path string, content []byte) error` (private temp file, sync, rename, busy retry); `ReadFile(path string) ([]byte, error)` (busy retry); `Lock(path string, timeout time.Duration) (unlock func(), err error)`.

- [ ] Move `TestWhileBusy`/`TestWhileBusyGivesUp`; add `TestReplaceFileIsPrivate`, `TestLockExcludes`. Config tests pass unchanged.
- [ ] Fail, implement, pass. Commit `refactor: share the private file helpers`.

### Task 2: Logins and their encryption
**Files:** Create `internal/credential/{login.go,seal.go}` and tests.
**Produces:**
- `type Secret string`: `String`, `GoString`, `Format`, `MarshalJSON`, `MarshalText` all give `[redacted]` (empty stays empty); `Reveal() string`
- `type Kind string` (`Device = "device"`, `ClientCredentials = "client_credentials"`)
- `type Login struct{ Kind Kind; AccessToken, RefreshToken Secret; Expiry time.Time; Scopes []string; Hosts config.Hosts }`
- unexported `encodeFile(profileID string, l Login, key []byte) ([]byte, error)` (nil key: protection `none`) and `decodeFile` / `protectionOf(content)`

Rules: file is JSON `{"version":1,"protection":"keychain","nonce":…,"data":…}` or `{"version":1,"protection":"none","login":{…}}`. AES-256-GCM, 32-byte key, fresh 12-byte nonce, additional data = profile id + version. Decode errors never quote content. A newer version is a distinct error.

- [ ] Tests `TestSecretNeverPrints` (Review Focus 1), `TestSealRoundTrip` (no token in the bytes, nonce differs each time), `TestSealRefuses` (wrong key, other profile, flipped byte, truncated, empty, unknown protection, newer version).
- [ ] Fail, implement, pass. Commit `feat: encrypt stored logins`.

### Task 3: Keychains
**Files:** Create `internal/credential/{keyring.go,security.go,library.go}` and tests. Modify `go.mod`.
**Produces:**
- `type Keyring interface{ Get(ctx, account) (string, error); Set(ctx, account, value) error; Delete(ctx, account) error }`
- `var ErrNoEntry, ErrNoKeychain error`
- `System(goos string, getenv func(string) string) Keyring`

Rules: macOS runs `/usr/bin/security`: `find-generic-password -s wink-cli -a <account> -w`; set with `security -i` and the command on stdin, then read back and compare; `delete-generic-password`. Exit 44 is `ErrNoEntry`; a missing program is `ErrNoKeychain`; other failures carry the exit status and standard error, never standard output. Accounts and values are checked to be hex and base64 before they enter a command. Elsewhere the library: `ErrNotFound` → `ErrNoEntry`; unsupported platform → `ErrNoKeychain`; on Linux, no `DBUS_SESSION_BUS_ADDRESS` and no socket `$XDG_RUNTIME_DIR/bus` → `ErrNoKeychain` without calling the library, as is a D-Bus `ServiceUnknown` error. Every call is limited to 60s: the macOS process is killed, a library call is abandoned.

- [ ] Tests `TestSecurityBackend` (Review Focus 5, with a fake runner), `TestLibraryBackend` (fake functions; every mapping; Linux detection table), `TestKeychainCallsAreLimited`.
- [ ] Fail, implement, pass. Commit `feat: reach the system keychains`.

### Task 4: The store
**Files:** Create `internal/credential/store.go` and test.
**Consumes:** Tasks 1-3.
**Produces:**
- `type Options struct{ Dir string; Keyring Keyring; Insecure bool; Warn func(string) }`; `NewStore(Options) *Store`
- `(*Store) Load(ctx, profileID string, hosts config.Hosts) (Login, error)`
- `(*Store) Save(ctx, profileID string, l Login) error`
- `(*Store) Update(ctx, profileID string, hosts config.Hosts, change func(Login) (Login, error)) (Login, error)`
- `(*Store) Delete(ctx, profileID string) error`

Rules: as the spec's "Behaviour" and "Errors". Errors are `*clierr.Error`: `AuthRequired` for not logged in, `General` for a failing or unseen keychain, a newer file version, or a file that cannot be read or written. An invalid or empty id: `Load` is not logged in, the others are errors. Save and update hold `<file>.lock` (3 minutes). Save reuses an existing key. `Update` keeps the protection and refuses a change of hosts. Saving plain on request removes the key. `Delete` with no file does not touch the keychain.

- [ ] Tests `TestSaveAndLoad`, `TestHostsMustMatch` (each of the three), `TestProtectionChoice` (table: keychain state × existing file × requested; warnings), `TestFailingKeychainWritesNothing` (Review Focus 3), `TestUpdate` (parallel increments, protection kept, error leaves the file), `TestFirstSavesAtOnce` (Review Focus 4), `TestDelete`, `TestBadInputs` (Review Focus 2), `TestNoTokenInErrors`, modes.
- [ ] Fail, implement, pass. Commit `feat: store logins per profile`.

### Task 5: Wiring and documentation
**Files:** Create `internal/credential/location.go` and test, `internal/cmd/credentials.go` and test. Modify `internal/cmd/{configurations.go,settings.go}`, `README.md`.
**Produces:** `Dir(goos string, getenv func(string) string) string`; `Insecure(getenv) (bool, error)`.

Rules: `Dir` is `credentials` beside the config file, except Windows without `WINK_CONFIG_DIR`: `%LocalAppData%\wink\credentials`; `""` when unknown. `WINK_INSECURE_STORAGE`: `1`/`true` on, empty/`0`/`false` off, anything else a usage error. `configurations delete` deletes the profile's login after the profile; a failure is a warning and the command succeeds. The session's keyring is replaceable in tests. README "Authentication" says where logins are kept, the fallback, the macOS caveat, shared folders and Windows permissions, and keeps unbuilt commands marked as planned.

- [ ] Tests `TestDir`, `TestInsecure`, `TestDeletingAProfileDeletesItsLogin` (fake keyring; warning on failure), `TestAStoredTokenStaysOutOfTheTrace` (store → a token source → `api.Client` with `Debug`).
- [ ] Fail, implement, pass; `make ci` and `make snapshot`. Commit `feat: delete a profile's login with it`.
