# Config, profiles and environment presets (#2): design

Status: approved 2026-11-29. Issue: https://github.com/wink-travel/cli/issues/2

## Intent
People and agents switch between production, staging, local and several logins. Named profiles keep those contexts apart, so a staging token never ends up calling production.

Goals: #2's scope and acceptance criteria.
Non-goals: logging in or storing tokens (#6), HTTP calls (#3), choosing an account by name (#10), shell completion (#21).
Anti-goals: a stored login reaching a server it was not made against; a profile's account or hosts being carried into another environment. Accounts and hosts the user gives by flag or environment variable are applied as given.

## Approaches
- **Chosen:** our own `internal/config` package: a typed file read with the YAML library already in use, and one resolver function.
- Rejected: Viper. Its precedence is per key, so the environment rule below would be layered on top, and we would still need our own atomic writes, permissions and key validation.

For mixing environments, **chosen:** the environment brings its own context. Rejected: refusing a differing `--env`; mixing every key independently.

For changed hosts, **chosen:** a login is tied to the servers it was made against. Rejected: also ignoring `WINK_ACCOUNT` and host variables left over from another environment (harder to explain, awkward in CI); leaving host overrides unguarded.

## File
- Directory: `WINK_CONFIG_DIR`; else on Windows `%AppData%\wink`; else `$XDG_CONFIG_HOME/wink` (ignored if relative), else `~/.config/wink` (macOS too).
- File `config.yaml`:

```yaml
active_profile: staging
profiles:
  staging:
    id: 9b2e...
    env: staging
    account: 3f0c...
    output: table
    api_host: https://example.test
```

- A missing file means one profile, `default`, with nothing set. Nothing is written until a command changes something.
- Written atomically (temporary file in the same directory, then rename), mode `0600`, directory created `0700`. A symlinked file is written through to its target, which is created if it does not exist yet. On Windows, reading and renaming are retried while another process has the file open. A lock file serialises read-modify-write, so parallel processes do not lose changes (`github.com/gofrs/flock`).
- No secrets: there is no key that holds one, unknown keys are rejected, and host URLs may not carry user information.
- Comments in a hand-edited file are not preserved.

## Keys
| key | values | environment variable | flag |
|---|---|---|---|
| `env` | `prod` (default), `staging`, `local` | `WINK_ENV` | `--env` |
| `account` | non-empty, no spaces or control characters | `WINK_ACCOUNT` | `--account` |
| `output` | `json`, `yaml`, `table`, `text` | `WINK_OUTPUT` | `-o` |
| `api_host` | host URL | `WINK_API_HOST` | none |
| `integrations_host` | host URL | `WINK_INTEGRATIONS_HOST` | none |
| `iam_host` | host URL | `WINK_IAM_HOST` | none |

A host URL is `https://host[:port]` with no path, query, fragment or user information; `http` is accepted for loopback addresses only. The presets are the table in #2.

The profile itself is chosen by `--profile`, then `WINK_PROFILE`, then `active_profile`, then `default`. Profile names are a lowercase letter followed by up to 62 lowercase letters, digits or hyphens. An empty environment variable counts as unset; an empty `--profile`, `--env` or `--account` is a usage error.

## Resolving
One pure function takes the flags, the environment and the file, and returns the profile, env, account, output, three hosts and the **login profile** (whose stored login #6 may use).

Each key: flag, then environment variable, then profile, then preset or built-in default.

**Environment rule:** the profile's environment is its `env`, or `prod` when unset. If the resolved env differs from it (through `--env` or `WINK_ENV`), the profile's `account` and three host overrides are ignored and there is no login profile. `output` still applies, and so do accounts and hosts given by flag or environment variable.

**Login rule (for #6):** a stored login records the `iam`, `api` and `integrations` hosts it was made against and is used only when all three resolved hosts equal them; otherwise the user is not logged in. This holds however a host changed: environment, `set`, or environment variable. The resolver returns hosts in one canonical form (lower-case scheme and name, no default port, no trailing slash) so that they compare exactly.

(Our call) Each stored profile has a random `id`, created when it is first written. #6 keys a login by that id, so deleting and re-creating a name, or a second `WINK_CONFIG_DIR`, never picks up an old login.

**Output:** a configured format (`WINK_OUTPUT` or the profile's) applies only when none of `-o`, `--jq`, `--template` and `--columns` is given, so it can never make a valid command line fail; `WINK_OUTPUT` is then not even checked. It also applies to piped output and to error messages.

## Commands
- `wink config configurations create <name>`: takes `--env` and `--account` as initial values. Does not activate; if `active_profile` already names the new profile, it is active from the start and wink says so. An existing name is an error.
- `wink config configurations activate <name>`: warns on stderr if `WINK_PROFILE` would override it.
- `wink config configurations list`: name, active, env, account.
- `wink config configurations describe <name>`: the stored values and the hosts that profile alone resolves to.
- `wink config configurations delete <name>`: the active profile and `default` cannot be deleted. No confirmation prompt until #17.
- `wink config set <key> <value>`, `get <key>`, `unset <key>`, `list`: act on the profile chosen as above. `get` and `list` show stored values, not resolved ones; an unset key gives an empty value and exit 0. `--env` and `--account` are usage errors on these four and on `configurations activate`, `list`, `describe` and `delete`. `create --account` without `--env` fails with exit 2 when `WINK_ENV` names another environment than `prod`. A command that would change nothing leaves the file as it is. (Our call) `set` and `unset` of `account` or a host also fail with exit 2 when `WINK_ENV` differs from the profile's environment, so a value from one environment is not stored in another's profile.
- **Changing a profile's environment** (`set env`, `unset env`) removes its `account` and host overrides, which belonged to the old one, and says on stderr what was removed.

## Errors
- Exit 2: unknown key, unknown value (the message lists the valid ones), invalid host or name, unknown profile (the message lists the profiles), whether it came from a flag, an environment variable or an argument.
- Exit 1: the file cannot be read, parsed, validated or written. The message names the file, and the key when one is at fault. Unknown keys in the file are rejected. An `active_profile` that names no profile is an unknown profile (exit 2) rather than a broken file, so that `configurations` can repair it; `wink version` warns and carries on.
- `help`, `completion` and `--version` never read the file. `wink version` warns on stderr and carries on if it is broken.

## Also
README "Accounts, profiles and environments" and "Output" are updated to match.

## Left to the builder
Package layout, type names, message wording, table column headings.

## Testing
Tests first. A table test of precedence for every key, including the environment rule and canonical hosts; round-trip, permission and atomic-write tests for the file; a parallel-writers test; command tests for each verb and each exit code. Coverage stays at 80% or more.
