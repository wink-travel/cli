# Config and Profiles Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** Named profiles, environment presets and one precedence resolver for `wink` (#2).

**Architecture:** A new `internal/config` package owns the file, its validation and a pure resolver. `internal/cmd` loads it before a command runs and adds the `wink config` commands.

**Tech Stack:** Go 1.26, cobra, `go.yaml.in/yaml/v3`, `github.com/gofrs/flock` (newest that keeps `go 1.26` in go.mod).

**Spec:** docs/superpowers/specs/2026-11-29-config-profiles-design.md

## Global Constraints
- `go.mod` stays at `go 1.26`. CLI text is English only. Public repo: no secrets.
- Keys: `env account output api_host integrations_host iam_host`. Envs: `prod staging local`. Exit 2 for bad input, 1 for a bad or unwritable file.
- Return new values; never mutate a `File` or `Profile` passed in.
- No test may read or write the real home directory.
- Coverage at least 80% in each package. `make ci` green before review.
- Branch `feat/config-profiles`; conventional commits, signed.

## Review Focus
1. A host written differently but equal (`HTTPS://API.wink.travel:443/`) resolves to the preset string; a look-alike (`https://api.wink.travel.evil.test`, `https://api.wink.travel@evil.test`, `http://127.0.0.1.evil.test`) never does (Task 1).
2. A hand-edited file: empty, comments only, `profiles:` with no value, a profile with no value, duplicate ids, wrong YAML type: a clear one-line error or the default, never a panic (Task 2).
3. A broken file must not stop `help`, `completion`, `--version` or `version` (Task 5).
4. A broken or stale selection (`WINK_PROFILE=nope`) must not stop the `configurations` commands that fix it (Task 6).
5. A configured `output: table` with `--jq` or `--template` still works (Task 5).

---

### Task 1: Keys, values and hosts
**Files:** Create `internal/config/{keys.go,hosts.go}` and tests.
**Produces:**
- `type Profile struct{ ID, Env, Account, Output, APIHost, IntegrationsHost, IAMHost string }` (yaml `id env account output api_host integrations_host iam_host`, all `omitempty`)
- `type Hosts struct{ API, Integrations, IAM string }` (json `api integrations iam`); `Preset(env string) Hosts`
- `const DefaultEnv, DefaultProfile = "prod", "default"`
- `Keys() []string`; `(Profile) Value(key string) (string, error)`; `(Profile) With(key, value string) (Profile, error)` (validates and canonicalises; `""` unsets)
- `ValidateName(name string) error`; `CanonicalHost(raw string) (string, error)`

Rules: name `^[a-z][a-z0-9-]{0,62}$`. Account: non-empty, no whitespace or control characters. Output values come from the `output` package formats. Hosts: `https://host[:port]`, or `http` only when the host is `localhost` or a loopback IP; no user info, path other than `/`, query or fragment; result is lower-case scheme and host, default port (443/80) and trailing slash removed. All errors are `clierr.Usagef` and list the valid values or form.

- [ ] Tests `TestPresets` (the #2 table, each already canonical), `TestWithValidatesEveryKey`, `TestUnknownKeyListsKeys`, `TestValidateName`, `TestCanonicalHost` (Review Focus 1 plus `[::1]`, port, empty host, trailing dot rejected, non-ASCII rejected).
- [ ] Fail, implement, pass. Commit `feat: add config keys and environment presets`.

### Task 2: Locating and reading the file
**Files:** Create `internal/config/{paths.go,file.go}` and tests.
**Produces:**
- `Path(goos string, getenv func(string) string) string` (full path of `config.yaml`, or `""` when no directory can be determined; home is `HOME`, Windows uses `APPDATA`)
- `type File struct{ Active string; Profiles map[string]Profile }` (yaml `active_profile profiles`)
- `Load(path string) (File, error)`; `(File) Get(name string) (Profile, bool)` (`default` always exists); `(File) ActiveName() string`; `(File) Names() []string` (sorted, includes `default`)

Rules: missing file or empty path gives the zero `File`. Decode with `KnownFields(true)`; validate every name, value, `active_profile` (must exist) and `id` (32 hex digits, unique). Errors are `*clierr.Error{Code: General, Title: "Config error"}`, one line, naming the file and the key; an unknown key lists the valid keys.

- [ ] Tests `TestPath` (table: `WINK_CONFIG_DIR`, `XDG_CONFIG_HOME`, relative XDG ignored, `HOME`, Windows, nothing set), `TestLoad` (valid, missing, Review Focus 2, unknown key at both levels, bad value, unknown active profile, unreadable).
- [ ] Fail, implement, pass. Commit `feat: read the config file`.

### Task 3: Writing the file
**Files:** Create `internal/config/store.go` and test. Modify `go.mod`.
**Produces:** `Update(path string, change func(File) (File, error)) error`; `(File) WithProfile(name string, p Profile) File`; `(File) Without(name string) File`; `(File) WithActive(name string) File`.

Rules: create the directory `0700`; hold `<path>.lock` (10s timeout) across load, change, write; give every stored profile without an `id` 16 random bytes in hex; write a temporary file in the target's directory (`0600`), sync, rename; resolve a symlinked file and write its target, a dangling link is an error; remove the temporary file on failure; an error from `change` is returned unchanged and nothing is written; an empty path is a `General` error naming `WINK_CONFIG_DIR`.

- [ ] Tests `TestUpdateRoundTrips`, `TestUpdateIsPrivateAndAtomic` (mode `0600`, tightened from `0644`, no leftovers), `TestUpdateKeepsIDs`, `TestUpdateWritesThroughASymlink`, `TestFailedChangeWritesNothing`, `TestParallelUpdatesKeepEveryProfile` (20 goroutines, 20 profiles). Mode and symlink tests skip on Windows.
- [ ] Fail, implement, pass. Commit `feat: write the config file atomically`.

### Task 4: Resolving settings
**Files:** Create `internal/config/resolve.go` and test.
**Produces:**
- `type Inputs struct{ Profile, Env, Account string; Getenv func(string) string }` (flag values; `""` means not given)
- `type Settings struct{ Profile, Env, Account, Output string; Hosts Hosts; LoginID string }`
- `Selected(f File, in Inputs) (name string, p Profile, err error)` (unknown profile: usage error listing `Names()`)
- `Resolve(f File, in Inputs) (Settings, error)`
- `ConfiguredOutput(f File, in Inputs) (string, error)` (`WINK_OUTPUT`, else the selected profile's if it exists)

Rules: each key is flag, `WINK_*`, profile, preset. When the resolved env differs from the profile's (unset means `prod`), drop the profile's account and hosts and leave `LoginID` empty; otherwise `LoginID` is the profile's `id`. Hosts come out canonical. A bad flag or variable value is a usage error naming it. `Output` is `""` when nothing is configured. The doc comment on `LoginID` states the spec's login rule for #6.

- [ ] Test `TestPrecedence`: a table with, for each of profile, env, account, output and the three hosts, a case per source that wins; the environment rule via flag and via `WINK_ENV`; same env given explicitly keeps everything; account and host variables survive a switch; `Resolve` leaves its inputs unchanged.
- [ ] Test `TestResolveRejects`: unknown profile (flag and variable), bad `WINK_ENV`, `--env`, `WINK_API_HOST`, `WINK_OUTPUT`.
- [ ] Fail, implement, pass. Commit `feat: resolve settings from flags, environment and profile`.

### Task 5: Apply settings to commands
**Files:** Create `internal/cmd/{settings.go,settings_test.go}`. Modify `internal/cmd/{root.go,execute.go,version.go}`, `cmd/wink/main_test.go` (set `WINK_CONFIG_DIR` to a temp dir).
**Consumes:** Task 2 and 4. **Produces:** a per-root `session` holding the configured output, used by `render`; `inputs(cmd, streams) config.Inputs`; `configPath(streams) string`.

Rules: before any runnable command except `help`, `completion`, shell-completion requests and command groups showing help: load the file and call `Resolve`. `version` instead warns on stderr and continues when the file is broken. The configured output applies only when none of `-o`, `--jq`, `--template`, `--columns` is given. Error output picks: valid `-o`, else `json` for `--jq`/`--template`, else the configured format (best effort: a second failure is not reported), else by terminal.

- [ ] Tests: `WINK_OUTPUT=yaml` and a profile `output` change `version`; `-o` beats both; configured `table` with `--jq` and `--template` works; errors follow the configured format; `--env bogus`, `--profile nope`, bad `WINK_OUTPUT` exit 2; a broken file gives exit 0 plus a warning for `version`, exit 0 for `help`, `completion bash`, `--version`, `config`.
- [ ] Fail, implement, pass. Commit `feat: apply profile settings to commands`.

### Task 6: wink config commands
**Files:** Create `internal/cmd/{config.go,configurations.go}` and tests. Modify `internal/cmd/root.go`, `README.md`.
**Consumes:** Tasks 3-5.

Rules: as the spec's "Commands" section. `configurations` verbs do not call `Resolve`, so a bad selection never blocks them. `set`, `get`, `unset`, `list` call only `Selected`, inside `Update` when writing. Setting or unsetting a value that changes the effective env clears `account` and the hosts. Output: `list` is a list of `{name, active, env, account}`; `describe` is `{name, active, <stored keys>, hosts}`; `config list` is an object of stored keys; `get` is the string; writes print one confirmation line to stderr and nothing to stdout.

- [ ] Tests, each against a temp `WINK_CONFIG_DIR`: every verb's success; create existing or invalid name, delete active or `default`, unknown profile, unknown key (lists keys), bad value → 2; broken file → 1 naming it; env change clears and says so; `set account` under a differing `WINK_ENV` → 2; `--env` on `set` → 2; `activate` warns under `WINK_PROFILE`; Review Focus 4; switching profiles changes resolved hosts and account.
- [ ] Update README "Accounts, profiles and environments" (keys, variables, environment and login rules, file location) and "Output and exit codes" (configured format); keep unbuilt commands marked as planned.
- [ ] Fail, implement, pass; `make ci` and `make snapshot`. Commit `feat: add the wink config commands`.
