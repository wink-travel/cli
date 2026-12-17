# Accounts and profiles

## Accounts

Most platform operations are scoped to an **account** (a managing entity: a hotel, chain, agency, creator, …). Choose one per profile, and later commands fill it in.

```bash
wink account list                     # id, name, uniqueId, type, status
wink account list --type HOTEL
wink account select "Hotel Example"   # or its id or uniqueId; no argument asks which
wink account current                  # the selected account, and what selected it
wink account get                      # everything about it
wink webhooks list --account "Hotel Example"   # another account, for one command
```

- An account is named by its id, its `uniqueId` or its whole name, ignoring case. Partial names never match.
- `wink account get` prints all the platform sends, **including managers and payout bank details**: take care where that output goes.
- `wink account current` exits 5 when no account is selected.

## Profiles

A profile keeps its own environment, account, output format and login, like a gcloud configuration.

```bash
wink config configurations create staging --env staging
wink config configurations activate staging
wink config set account <id>
wink config configurations describe staging
wink config configurations list
```

A new profile has no login: run `wink auth login` with it active, or with `--profile staging`.

`wink config set`, `get`, `unset` and `list` act on the profile named by `--profile`, else `WINK_PROFILE`, else the active one. Deleting a profile deletes its login.

## Settings

Each setting resolves in this order: flag, environment variable, profile, default.

| Setting | Values | Environment variable | Flag |
|---|---|---|---|
| `env` | `prod` (default), `staging`, `local` | `WINK_ENV` | `--env` |
| `account` | an account id or `uniqueId`; the flag and variable also take a name | `WINK_ACCOUNT` | `--account` |
| `output` | `json`, `yaml`, `table`, `text` | `WINK_OUTPUT` | `-o` |
| `api_host` | `https://host[:port]` | `WINK_API_HOST` | |
| `integrations_host` | `https://host[:port]` | `WINK_INTEGRATIONS_HOST` | |
| `iam_host` | `https://host[:port]` | `WINK_IAM_HOST` | |

Environments are kept apart. With `--env` or `WINK_ENV` naming a different environment than the profile's, the profile's account, hosts and login are not used. Changing a profile's `env` removes its account and hosts.

The settings are kept in `config.yaml` under `$XDG_CONFIG_HOME/wink` or `~/.config/wink` (Windows: `%AppData%\wink`); `WINK_CONFIG_DIR` overrides the directory. The file holds no secrets.

All options: [`wink account`](commands/wink_account.md#wink-account) and [`wink config`](commands/wink_config.md#wink-config).
