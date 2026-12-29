# wink — the Wink Platform CLI

![status: work in progress](https://img.shields.io/badge/status-work%20in%20progress-orange)

> [!WARNING]
> **Work in progress.** `0.1.0` is the first release, and every detail may change before v1.0. What is marked *planned* on this page does not exist yet; the rest does. Progress is tracked in the [v1 epic (#27)](https://github.com/wink-travel/cli/issues/27).

`wink` is the command-line interface for the [Wink Platform](https://wink.travel). With it you can sign in, choose the account you work in, and call any platform operation from a terminal, a CI job, or an AI agent.

It works the way `gh`, `stripe` and `gcloud` do. You log in once and select an account, then run commands that return JSON you can pipe, filter, or hand to an agent.

## Documentation

- Guides: [getting started](docs/getting-started.md), [authentication](docs/authentication.md), [accounts and profiles](docs/accounts-and-profiles.md), [output and exit codes](docs/output-and-exit-codes.md), [using the CLI from agents](docs/agents.md)
- [Command reference](docs/commands/README.md): every command and its options
- [From the MCP servers to commands](docs/mcp-migration.md)

## Why a CLI when there is an MCP server?

The platform already offers an MCP server with about 500 tools spread over 16 toolset endpoints. For an agent that has a shell, the CLI is often the easier route:

- **No per-session tool loading.** An agent doesn't load hundreds of tool schemas into its context up front. It runs `wink commands --json` or `wink <group> --help` when it needs to, and only for the part of the platform it's using.
- **Composable.** Output pipes into `jq`, files, scripts and other CLIs. A multi-step job can be one shell pipeline instead of a chain of tool calls.
- **One login, many processes.** Credentials live in the OS keychain and refresh by themselves, so parallel agents and CI jobs share a single session.
- **Same contract as the API.** Resource commands are generated from the platform's published OpenAPI specs, so they track what is actually deployed.

## Quick start

**With Homebrew**, on macOS and Linux, which also installs tab completion for bash, zsh and fish:

```bash
brew install wink-travel/tap/wink-cli
brew update && brew upgrade wink-cli   # later, to upgrade
```

**Download** the archive for your system from the [latest release](https://github.com/wink-travel/cli/releases/latest) (macOS, Linux and Windows, `amd64` and `arm64`), unpack it and put `wink` on your `PATH`. With the GitHub CLI, on an Apple silicon Mac:

```bash
gh release download -R wink-travel/cli -p 'wink_*_darwin_arm64.tar.gz'
tar -xzf wink_*_darwin_arm64.tar.gz wink
```

The macOS binaries are not notarized. If you downloaded with a browser and macOS refuses to run `wink`, remove the quarantine mark: `xattr -d com.apple.quarantine wink`. See [Verifying a download](#verifying-a-download) to check the signature.

**With Go** 1.26 or later:

```bash
go install github.com/wink-travel/cli/cmd/wink@latest
```

`go install` puts `wink` in `$(go env GOPATH)/bin` (or `$GOBIN`): add that directory to your `PATH` if `wink` is then not found.

**In a container**, for CI jobs. The image's entry point is `wink`, and it takes a [machine client](#ci-and-unattended-agents) from the environment:

```bash
docker run --rm -e WINK_CLIENT_ID -e WINK_CLIENT_SECRET ghcr.io/wink-travel/cli:latest account list
```

Then:

```bash
# sign in with the OAuth 2.0 device flow: opens your browser, you approve, done
wink auth login

# see the accounts (managing entities) you can act on, and pick one
wink account list
wink account select "Hotel Example"

# call generated commands; the selected account is filled in for you
wink webhooks list -o json
wink extranet rate-plan list --jq '.[].name'

# or call any endpoint directly, gh-api style
wink api /api/managing-entity/{account}/webhook/list
```

### Tab completion

Homebrew installs it. However else you installed `wink`, add it for your shell, then start a new one:

```bash
# bash, with the bash-completion package installed
mkdir -p ~/.local/share/bash-completion/completions
wink completion bash > ~/.local/share/bash-completion/completions/wink

# zsh: any directory on your fpath, set before compinit runs
mkdir -p ~/.zfunc && wink completion zsh > ~/.zfunc/_wink
echo 'fpath=(~/.zfunc $fpath); autoload -U compinit; compinit' >> ~/.zshrc

# fish
wink completion fish > ~/.config/fish/completions/wink.fish
```

In PowerShell, add `wink completion powershell | Out-String | Invoke-Expression` to your profile. On macOS, bash needs the package `bash-completion@2`, and `wink completion bash --help` says more for each shell.

Besides commands and flags, Tab completes profiles, the keys of `wink config set`, `get` and `unset`, `--env`, `--output`, options that take one of a fixed list of values, and your accounts (`--account`, `wink account select`, `wink account get`):

- The list of accounts is kept for 5 minutes for each profile, in `completion/` beside `config.yaml`: ids, unique ids and names, never a token. `wink auth logout` and `wink config configurations delete` remove it.
- When it is older, completing asks the platform once and waits at most 1 second.
- Completion never asks you to sign in and never renews a login. Once the access token has expired and the kept list is older than 5 minutes, no accounts are offered until another command has renewed the login.
- No accounts are offered when you are signed out, or with `WINK_TOKEN`, `WINK_CLIENT_ID` or `WINK_CLIENT_SECRET` set.

### Update notices

On a terminal, `wink` says when a newer release is out and how to upgrade the way you installed it (Homebrew, `go install` or a download). It also says when the [agent skills](#agent-skills) you installed are older than the ones in the binary, so that you can run `wink skills update`. Each is one line on stderr, after the command's own output, at most once a day.

- The command never waits for this. At most once every 24 hours `wink` starts itself in the background to ask GitHub for the latest release, and a later command reads the answer. A lookup that fails says nothing and changes no exit code.
- The request carries no token, account or other data about you, not even the version you have. GitHub sees your IP address, as with any request.
- Nothing is looked up or shown when stdout or stderr is not a terminal, when `CI` is set, with `--dry-run`, in a build that is not a release, when you asked for JSON, YAML or a table (`-o`, `--jq`, `--template`, or a configured format), or before the directory of [`config.yaml`](#accounts-profiles-and-environments) exists.
- A lookup that fails is tried again after an hour, not a day. A release can reach GitHub before Homebrew or the Go module proxy, so the upgrade may not see it at first.
- On Windows the background copy of `wink` keeps `wink.exe` open for up to 5 seconds. An upgrade started in that time can fail with "file in use"; run it again.
- Set `WINK_NO_UPDATE_NOTIFIER=1` to switch it off. Any value that is not empty does.

The times and the answer are kept in `update`, which is created the first time a notice is due, beside [`config.yaml`](#accounts-profiles-and-environments).

## Command model

| Kind | Commands | Source |
|---|---|---|
| Core | `auth`, `account`, `config`, `api`, `skills`, `commands`, `schema`, `completion`, `version` | hand-written |
| Resource groups | `extranet`, `booking-engine`, `settings`, `studio`, `link-manager`, `social`, `payment`, `travel-agent`, `user`, `reference`, `webhooks`, `channel-manager` | generated from the platform's OpenAPI specs |
| Shortcuts (see [Shortcuts](#shortcuts)) | `booking`, `property`, `rate`, `webhook`, `analytics` | hand-written wrappers over the most common flows |

## Shortcuts

A few workflows have shorter names. Each shortcut is the generated command it names in its `--help`, with the same request and the same question before anything that is hard to undo (`--yes`, `--dry-run`, `-o` and the rest work as they do there). They are listed by `wink commands` and described by `wink schema`.

| Shortcut | Is |
| --- | --- |
| `wink booking list [--state S] [--search TEXT]` | `wink extranet booking list-hotel-bookings` |
| `wink booking get <booking>` | `wink extranet booking show-hotel-booking` |
| `wink booking cancel <booking> --cancellation-type … --reason …` | `wink extranet booking cancel-hotel-booking` |
| `wink booking resend-confirmation <booking>` | `wink extranet booking resend-confirmation-email` (sends the empty body the platform asks for) |
| `wink property get` | `wink extranet property show-hotel-by-manager` |
| `wink property update profile\|services\|reservations-desk` | `update-profile`, `update-services`, `update-reservations-desk` of `wink extranet property` |
| `wink rate grid --from D --to D [--room-type ID] [--rate-plan ID]` | `wink extranet daily-rate search-hotel-rates` |
| `wink webhook list\|create\|test\|deliveries\|redeliver\|rotate-secret` | `wink webhooks list`, `create`, `delivery send-test-event`, `delivery search`, `delivery redeliver`, `rotate-secret` |
| `wink analytics overview` | `wink extranet booking show-overview` |

- **`rate grid`** asks the platform for every room type and rate plan of the days, then keeps the rows of the `--room-type` and `--rate-plan` ids you give (repeat an option for several). Every field of a row stays as the platform sent it, and each row gains `date` (`2027-01-31`); rows are in the order of date, room type and rate plan. `-o table` shows date, room type, rate plan, rate, currency, quantity and availability.
- **`booking list`** filters by state and by traveler name or email, as the platform's list does. It has no date filter, because that list takes none; `wink extranet booking search-hotel-bookings` takes a filter payload.
- **`property update`** has one command for each part of a property that the platform can change on its own: the profile, the services (amenities, accessibility, security) and the reservations desk.
- **`webhook`** (one webhook) sits next to `webhooks` (all of the operations): every operation of the platform is under `wink webhooks`, the shortcut has the six that are used most.
- **`analytics overview`** shows the sales metrics that the extranet dashboard shows. For a period in hours, days, months or years, use `wink extranet analytics show-property-booking-analytics --type DAY --units 30`.

## Resource commands

Every operation of the [published REST specs](#development) has a command, `wink <group> <resource> <verb>`. Where the resource only repeats the group it is left out, as in `wink webhooks list`:

```bash
wink webhooks list                                      # of the selected account
wink extranet guest-room show <room-type>               # the last id of the path is the argument
wink extranet rate-plan list --account "Hotel Example"  # another account, for this command
wink webhooks --help                                    # what there is to do with webhooks
wink booking-engine lookup show <url-name> --type CITY               # query parameters are options
wink webhooks create --data @webhook.json               # a request body
```

- Discover them with `--help`: on a group, on a resource, and on a command, where it shows the description, the method and path, and what to give.
- The account in force fills the account in the path (`--account`, `WINK_ACCOUNT` or the profile). The last other id of the path is the argument, and ids before it are required flags.
- Three commands never use the selected account, so that they cannot act on one you did not name: `wink settings managing-entity remove`, `wink settings manager accept-invite` and `reject-invite` take the account id as their argument.
- **Query parameters** are options, named like the parameter in the spec (`--hotel-identifier`). A required one must be given, a list is given by repeating the option (`--include A --include B`), and a true or false one is `--flag` or `--flag=false`. Dates are `2026-01-31`, times `2026-01-31T09:30:00Z`. Where the spec has a fixed list of values the option accepts them in any case (`--state active` sends `ACTIVE`) and says which are allowed when it is wrong. Nothing you do not give is sent, defaults included.
- **Request bodies** are given with `--data`: `--data @webhook.json` reads a file, `--data -` standard input, and anything else is the JSON itself (`--data '{"name":"x"}'`). It must be one JSON value, and it is sent as you gave it. A body typed on the command line stays in your shell history and is shown by `ps` to other users of the machine: give one that holds a secret with `--data @file` or `--data -`. A command whose body is required says so when neither `--data` nor an option of its fields is given.
- **Body fields** that hold one value (text, numbers, true or false, dates, a fixed list of values) are options too: `wink webhooks update <id> --name "Front desk" --enabled=false`. With `--data` they are merged and the options win; the body is then written again with its keys in order, and a key given twice keeps its last value. `--data` alone is sent untouched, byte for byte. A value in `--data` is sent as you typed it: only an option writes a fixed-list value in the spec's spelling. A body typed in options stays in your shell history and is shown by `ps` just as `--data` is, so give a secret field with `--data @file` or `--data -`. An empty `--name ""` is sent as empty text (a date, a number or a fixed-list option cannot be empty). Nested objects and lists have no option: give them in `--data`. A field whose option name is taken has none either. `--help` lists them and says which are required.
- **The body is checked before anything is sent**: a required field that is missing or null, a field of another type, a value that is not one of the fixed list (compared in any case, but a body is sent as you wrote it: only the options write the spelling the spec uses, so write it that way in `--data` too), or a field the spec does not know is exit 2 with nothing sent (a body edited from what a `get` returned may hold fields the request does not take: `wink api` sends a body as it is). The message names the fields and never shows their values. Only the top level is checked, and a body that has no schema or is composed of others is not. A body that is a list must be a JSON array. Its items are checked the same way (the message names the item by its position, counting from 0 as `jq` does, so `item 2` is the third, and the field, never the value) when the schema says all there is to say about them: an item that is not an object is checked for its type and its fixed values only, and an item that is open, composed of others or has a member the platform fills in is not checked. `wink api` sends whatever you give it.
- **`--paginate`** is an option of the commands whose answer is a page of a list that they ask for in the usual way (the query parameter `page` of a `GET`, or a body); one list is shown as a page but asks with `pageNumber`, and has no `--paginate` (it is in their `--help`; `wink api --paginate` is the same code). It fetches every page and shows one answer with all the items in `content`; if a page fails, nothing is shown. Some searches and grids (`search-grid-latest`, `search-bookings` and others) answer with the page under `page`, next to a `list` or `funds`: there the items are in `page.content`, and the other members are those of the first page. Their total can be only a lower bound, so `wink` also goes on while a page is full and does not say it is the `last`, which can cost one request more that comes back empty; if the server refuses that request, it is a failed page like any other, and after a 400 or 404 the message says that the list may end there. A command that searches with a `POST` needs `page`/`size` or `skip`/`take` in its body (as options or in `--data`), as with `wink api`; without them the command is exit 2 and sends nothing.
- **`--if-match <version>`** is an option of the commands that update a record only if it has not changed: give the `version` field of the record you read, and it is sent as the `If-Match` header, as you wrote it. Without it the platform does not check. When the platform answers 412, or 409 about the version, the error says that the record has changed and to read it again.
- **Tables** (`-o table`) show a short list of columns for each list command, chosen from the fields of its answer (at most eight; `id`, `identifier`, `name`, `title` and `status` first, and none for a list whose rows have none of them) and shown whatever the data holds. For a page they are the rows of its `content` (`page.content` where the page is under `page`; the other members, such as `list` and `funds`, are then not in the table: use `-o json`), and one page of several is told on standard error (`page 1 of 4, 37 items`; where the totals can be lower bounds, `page 1, 20 rows: there may be more`). `--columns a,b` replaces the list. `-o json`, `-o yaml`, `--jq` and `--template` always see the whole answer, and `wink api` has no default columns, as it does not know the operation. Output stays JSON unless you ask for a table.
- **Uploads** (the `upload-media`-style commands, for example `wink extranet spa upload-media <id> --file a.jpg --file b.png`) take `--file PATH`: repeatable where the command takes several files, once where it takes one. wink reads and checks every file first, so a missing, empty or unreadable file, a directory or a pipe, or more than 64 MiB of files in all, is exit 2 and nothing is sent. A large upload may need a longer `--timeout` (the default is 60 seconds for the whole request). Only the file's name goes to the platform (not its folder), with a content type from its extension, or from what the file starts with. A dry run lists each part's name, file name, type and size, never what the files hold. Other request headers cannot be set; use `wink api` with `-H` for those.
- A few operations require a body that holds nothing, such as `wink user booking resend-confirmation-email <booking>`: give it `--data '{}'`.
- A few commands need one of two optional parameters, such as `wink booking-engine inventory show-property-content` with `--url-name` or `--hotel-identifier`. The commands cannot know that, and the platform answers 400 when neither is given.
- **Changes ask first only where they are hard to undo**, and only in these commands: see [Safe changes](#safe-changes). A command that is not on that list runs as soon as you run it, and with `--data` that includes almost all that change data. Try `--dry-run` first.
- Output, errors, retries and exit codes are those of `wink api`. The `channel-manager` commands go to the integrations server.
- Names follow the specs. An update of the specs can add, remove or rename commands.

## Authentication

| Method | When to use it | How |
|---|---|---|
| Device flow ([RFC 8628](https://datatracker.ietf.org/doc/html/rfc8628)) | People, and agents on a developer machine | `wink auth login` |
| Machine client (`client_credentials`) | CI and unattended agents | create an application in **My Account → Applications**, then set `WINK_CLIENT_ID` / `WINK_CLIENT_SECRET`, or `wink auth login --client-credentials` |
| Pre-issued token | Anything that already holds a bearer token | `WINK_TOKEN=…` |

When more than one is present, **`WINK_TOKEN` comes first, then a machine client from the environment, then the stored login of the profile.** `wink auth status` reports which is in use (`source`: `WINK_TOKEN`, `WINK_CLIENT_ID` or `profile`).

### CI and unattended agents

> **A machine client acts as the user who created the application.** Every call it makes is made as that user, and is limited to the accounts that user manages, and to the scopes picked for the application. Create it from a user whose access is no wider than the job needs.

```bash
# nothing is stored: each command takes the credential from the environment
export WINK_CLIENT_ID=… WINK_CLIENT_SECRET=…
wink api /api/profile

# or a bearer token that something else already holds, used as it is
WINK_TOKEN=… wink api /api/profile

# or keep the client in a profile; the secret is read from standard input, never from a flag
wink auth login --client-credentials --client-id "$ID" --client-secret-stdin <<<"$SECRET"
```

- A machine client's tokens last 8 hours and come with no refresh token. wink mints a new one shortly before the old one ends, and again if the platform rejects it. A token that is still good is kept between runs (in the credential store, under an id made from the client and the sign-in server), so a pipeline of many commands asks for one. A cache that cannot be written only costs another token. It is made from the client, the secret and the server, so a wrong or rotated secret finds none. Where there is no keychain the cached token, which is good for hours, is in a plain `0600` file, and wink does not warn about it.
- A credential of the environment is sent only to the hosts of one of Wink's environments. If `WINK_API_HOST`, `WINK_IAM_HOST` or `WINK_INTEGRATIONS_HOST` name others, as for a test server, set `WINK_ALLOW_CUSTOM_HOSTS=true` to say so.
- The secret is never accepted as a flag value, which would put it in shell history and process lists. `--client-secret-stdin` reads it from standard input; `WINK_CLIENT_SECRET` also works. From the environment it is never written to disk. With `wink auth login --client-credentials` it is stored with the login, encrypted like a refresh token, because nothing else can mint the next token. It is never shown, also not by `--debug`, and never in `config.yaml`.
- `WINK_CLIENT_ID` without `WINK_CLIENT_SECRET` (or the reverse) is an error, so that a job meant to use a client never falls back to some other login.
- `WINK_TOKEN` is sent as given: it is not refreshed, stored or checked for when it ends, and wink does not know when the platform will refuse it. An empty `WINK_TOKEN` is the same as none.
- A machine client takes the scopes of its application: `--scopes` and `--no-browser` do not apply.
- `wink auth logout` does not end a credential of the environment, and says so. A stored machine login is removed along with its secret; to end the client itself, delete the application.

```bash
wink auth login                 # production
wink auth login --env staging   # on a profile not yet used for another environment
```

wink shows a code and an address, opens your browser, and waits for you to approve. Then it keeps the login and says who you are. An access token lasts one hour; wink refreshes the login by itself when a command calls the platform.

- The platform remembers that you approved wink, so a browser that is already signed in may approve without asking. Check the name wink prints.
- `--env` turns a profile with no environment, account, hosts or login into that environment. Any other profile needs a matching one: `wink config configurations create staging --env staging`, then `wink auth login --profile staging`.
- `--no-browser` (or an empty `BROWSER`) leaves the browser alone; a non-empty `BROWSER` names the program to use.
- When stderr is not a terminal, as for an agent, wink writes one JSON line to stderr (`user_code`, `verification_uri`, `verification_uri_complete`, `expires_in`) to pass on to a person, and waits.
- `--scopes booking.read,inventory.read` asks for less than everything.
- If your hosts send a Wink sign-in to other servers, wink stops unless you pass `--allow-custom-hosts`.
- A login is replaced only by one for the same servers.
- `--insecure-storage` keeps the login in an unencrypted file.

Where a login is kept:

- Each profile's login is a file encrypted with a key that is in the OS keychain (macOS Keychain, Windows Credential Manager or Linux Secret Service). It lives in `credentials` beside `config.yaml`; on Windows, under `%LocalAppData%\wink` unless `WINK_CONFIG_DIR` is set.
- Where there is no keychain at all, as on a headless Linux machine or in a container, the login is saved in an unencrypted `0600` file with a warning. A keychain that exists but fails is an error. `WINK_INSECURE_STORAGE=1` asks for the plain file.
- A login is only used with the servers it was made against.
- Refresh tokens rotate, so parallel wink processes take turns: one refreshes and the others use what it got. When the sign-in server no longer accepts the refresh token, wink removes the login and exits 3.
- If the answer to a refresh is lost on the way, you may have to log in again.
- On macOS, other programs running as you can read the key with Apple's `security` tool without being asked.
- On Windows a plain file is protected only by the permissions of its directory.
- Do not share a config directory between machines or containers: the key stays where it was made.
- Deleting a profile deletes its login.

Checking the login, using it elsewhere and signing out:

```bash
wink auth status                # who you are, and whether the platform accepts the login
wink auth status --all          # every profile
curl -H "Authorization: Bearer $(wink auth token)" https://api.wink.travel/api/profile
wink auth logout                # or --profile <name>, or --all
```

- `status` calls the platform and reports a `state`: `ok`, `rejected` (log in again), `unchecked` (it could not tell) or `signed_out`. A rejected or missing login exits 3; with `--all`, a profile that is not signed in is only listed, and exits 3 when no profile is signed in. Other failures, such as an outage, keep their own exit code, so a script does not log in again because the network was down.
- `token` prints the access token and nothing else, refreshing it first when needed. It refuses to print to a terminal unless you pass `--force`. Anyone who has the token can act as you until it expires.
- `logout` deletes the stored login and asks the sign-in server to revoke the refresh token, so that a copy of it can no longer be used. An access token issued before that, for example one printed by `wink auth token`, stays usable until it expires, also when `revoked` is true. When the server does not confirm the revocation, signing out is local only, wink says so, and a copy of either token stays usable until it expires.
- A stored machine client has no refresh token to revoke: `logout` removes it and its secret from this computer only, and its access token stays usable until it expires. To end the client itself, delete its application.
- `logout` exits 0 once the login is removed here, whether or not the server revoked it: a script that cares reads `revoked`. It exits 1 when it could not finish: the login or its key could not be removed, or a newer login of the profile remains or could not be checked for; `error` says what. An interrupt that arrives while the token is being revoked still removes the login (`revoked` is then false), and one that stops `logout` before that, or with profiles of `--all` left to do, exits 1. A temporary file or an old keychain entry that could not be cleared away is only warned about, so read the warnings.
- `logout --all` signs out every profile without asking.

## Accounts, profiles and environments

Most platform operations are scoped to an **account** (a managing entity: a hotel, chain, agency, creator, …). Choose one per profile, and later commands will fill it in:

```bash
wink account list                     # your accounts: id, name, uniqueId, type, status
wink account list --type HOTEL
wink account select "Hotel Example"   # or its id or uniqueId; no argument asks which
wink account current                  # the selected account, and what selected it
wink account get                      # everything about it
wink account get <account>            # or about another one
```

- An account is named by its id, its `uniqueId` or its whole name, ignoring case. Partial names never match.
- A name that fits several accounts asks which one you mean at a terminal; otherwise wink lists them and exits 2.
- `select` checks your access and stores the id. A refused account exits 4 and changes nothing.
- `--account` and `WINK_ACCOUNT` act on another account for one command.
- `get` prints all the platform sends, **including managers and payout bank details**: take care where that output goes, such as a log or an agent's transcript.
- `current` exits 5 when no account is selected.

Named **profiles** work like gcloud configurations. Each one keeps its own environment, account, output format and login:

```bash
wink config configurations create staging --env staging
wink config configurations activate staging
wink config set account <id>
wink config configurations describe staging
```

`wink config configurations` also has `list` and `delete`; `wink config` has `get`, `unset` and `list`. `set`, `get`, `unset` and `list` act on the profile named by `--profile`, else `WINK_PROFILE`, else the active one.

| Setting | Values | Environment variable | Flag |
|---|---|---|---|
| `env` | `prod` (default), `staging`, `local` | `WINK_ENV` | `--env` |
| `account` | an account id or `uniqueId`; the flag and variable also take a name | `WINK_ACCOUNT` | `--account` |
| `output` | `json`, `yaml`, `table`, `text` | `WINK_OUTPUT` | `-o` |
| `api_host` | `https://host[:port]` | `WINK_API_HOST` | |
| `integrations_host` | `https://host[:port]` | `WINK_INTEGRATIONS_HOST` | |
| `iam_host` | `https://host[:port]` | `WINK_IAM_HOST` | |

Each setting resolves in this order: **flag → environment variable → profile → default.** The profile is the one named by `--profile`, else `WINK_PROFILE`, else the active one. Hosts default to those of the environment; plain `http` is accepted only for your own machine.

Environments are kept apart:

- With `--env` or `WINK_ENV` naming a different environment than the profile's, the profile's account, hosts and login are not used. Values you give by flag or variable still apply.
- Changing a profile's `env` removes its account and hosts.
- A login will only ever be used with the servers it was made against.

The settings are kept in `config.yaml` under `$XDG_CONFIG_HOME/wink` or `~/.config/wink` (Windows: `%AppData%\wink`); `WINK_CONFIG_DIR` overrides the directory. The file holds no secrets. Comments added by hand are lost when wink next writes it.

## Calling the API

`wink api <path>` calls any platform operation with your login, much like `gh api`.

```bash
wink api /api/managing-entity/{account}/webhook/list          # {account} is the selected account
wink api '/api/booking/list?size=50' --paginate               # every page of a list
wink api /api/managing-entity/{account}/extranet/booking/grid -F take=100 --paginate   # of a grid
wink api <path> -f name="My hook" -F active=true              # a POST with a JSON body
wink api <path> -X PUT --input body.json                      # a body from a file, or - for stdin
wink api <path> --form name=text --form files=@photo.jpg      # a multipart form: text parts, and files with @
```

- **`wink api` never asks.** A request that changes data is sent as soon as you run it. `--dry-run` shows it instead.
- `{account}` and `{managingEntityIdentifier}` work in the path and in a query written in it.
- `-f` sends a string; `-F` sends `true`, `false`, `null` and numbers as such, and `@file` as the file's text. With `-X GET`, or with `--input`, fields go to the query. Nested values need `--input`.
- `--form name=text` and `--form name=@file` send a multipart form (a POST unless `-X` says otherwise; the content type is set for you). It cannot be combined with `-f`, `-F`, `--input` or a `Content-Type` header, nor sent with `-X GET` or `HEAD`, and `@-` is not accepted, since a part needs a file name. A text part cannot start with `@`: it would be read as a file. Files are checked as for the resource commands (64 MiB of files in all, and only the file's name is sent).
- `-H 'Name: value'` sets a header, `--host api|integrations` the server, and `-i` shows the status and headers.
- Output is JSON, also on a terminal, unless a flag or setting says otherwise. Other kinds of answer, such as CSV or PDF, are written as they come.
- `--paginate` follows a `GET`, or a `POST` whose body has `page`/`size` or `skip`/`take`, and prints one page object with every item in `content`, so `--jq '.content[]'` works with or without it. A grid that holds its page under `page` keeps that shape (`--jq '.page.content[]'`), as described for [`--paginate` above](#resource-commands). If any page fails, nothing is printed. A `POST` page is never sent twice, so a long grid can end in exit 6.
- If an answer cannot be shown, for example with a `--jq` that does not fit it, the error says that the request was sent: check before running a write again.
- Answers are printed as the platform sends them and **may hold secrets or personal data**: take care where they go.

## Requests

These rules apply to the requests commands send to the platform, with two exceptions for signing in: while `wink auth login` waits for you, it keeps asking the sign-in server, also after a failed or timed-out answer, until the code expires; and refreshing a login has its own 30-second limit, whatever `--timeout` says, and a refresh that fails may be tried again later in the same command.

- `--timeout` is the time allowed for one request, with every retry and wait in it. The default is `60s`.
- `GET` and `HEAD` are retried, up to four attempts, when the server is busy, the connection cannot be made, or it drops. A timeout is not retried, including a timeout while connecting.
- `PUT` and `DELETE` are retried only when the server certainly did nothing: the connection could not be made (other than by timing out), or it answered "too many requests". `POST` and `PATCH` are never retried. If a write fails otherwise, check whether it happened before running it again.
- Redirects are followed only for reading, and only on the same server.
- `--debug` traces requests, responses and retries to stderr, without bodies. Tokens, cookies and values with names like `key`, `secret` or `code` are shown as `[redacted]`. A trace still shows paths and other values, so read it before sharing it.

## Output and exit codes

- `-o json|yaml|table|text`. JSON is the default when stdout is not a terminal, so agents and scripts get structured output without having to ask for it. A format set with `WINK_OUTPUT` or in the profile replaces that default, also when piped; `-o`, `--jq`, `--template` and `--columns` override it.
- `--jq <expr>` filters the output and `--template <go-template>` formats it. `--columns a,b` picks table columns.
- `--no-color`, `NO_COLOR` and `CLICOLOR_FORCE` control colour. `json` and `yaml` are never coloured.
- Errors go to stderr, in the same format as the output.
- Exit codes are stable and documented (`wink help exit-codes`), so callers can branch on them without parsing error text:

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | general error |
| 2 | usage / validation error |
| 3 | authentication required (log in again) |
| 4 | forbidden: not a member of that account, or a missing scope |
| 5 | not found |
| 6 | rate limited |
| 7 | server error |

## Safe changes

Agents make mistakes, so a command that changes data can be looked at first, and one that is hard to undo does not run by accident.

- `--dry-run` is an option of the resource commands and of `wink api`. It prints the request that would be sent and sends **nothing**: no request, no lookup of an account, no use of your login (it works logged out). The answer is one object, in the usual output formats: `dryRun`, `method`, `url`, `headers` (the token is `[redacted]`), `body`, `destructive` and `account`. An account given by name cannot be looked up, so the URL shows `ACCOUNT-ID` and `account` says which name a real run looks up. What is checked before sending is still checked, so a dry run finds mistakes. The body is shown as it would be sent and may hold secrets that you gave it: keep that output out of logs. For an upload or `--form` the body is the list of parts (name, file name, type, size), never their content.
- Many commands ask first, because they are hard to undo: every `delete`, the cancels and refunds of bookings, `rotate-secret`, the changes of payout and bank accounts, withdrawals, and a few more. The list is [`internal/generate/destructive.yaml`](internal/generate/destructive.yaml).
- On a terminal the command shows what it will do, to which account, and asks `Continue? [y/N]`; only `y` or `yes` goes on, and anything else is exit 1 with nothing sent. **Without a terminal it refuses (exit 2)** unless you pass `--yes` or set `WINK_ASSUME_YES=true` (or `1`). No terminal is never taken for a yes, also not when standard input holds the body (`--data -`). A `WINK_ASSUME_YES` that is neither true nor false is exit 2.
- After a command that is not a `GET` was answered, one line goes to standard error with the method, the path, the status and the account, so that a transcript records what was done. Standard output holds the answer only.
- A command that changes data and gets no answer after it was sent, or an answer from a gateway (502 or 504, exit 7), says that the request **may have been carried out**: look before sending it again. A 500 or 503 does not say so, as the platform itself answered. This holds for `wink api` too.
- `wink api` never asks and prints no such line. Commands that change data but are not on the list run at once.
- For an agent: use `--dry-run` to see a request, and pass `--yes` deliberately, not by habit.

## Finding commands from a program

An agent can learn what `wink` can do without scraping `--help`. Both commands work logged out, and are built from the same table as the commands themselves, so they cannot drift from them.

```sh
wink commands --json                       # every command: path, description, accountScoped, destructive, HTTP method and path
wink commands --group extranet             # one group
wink commands --search "cancel a booking"  # ranked on names and descriptions, best first
wink schema extranet activity create       # JSON Schema (2020-12) of its arguments, flags and body, and of its answer
```

- `wink schema` writes `{"command", "input", "output"}`. `input` has up to three parts: `arguments`, `flags` (by option name, without the options every command takes, such as `--profile` and `-o`) and `body` (the fields of the body with their types and allowed values; a body the generator checks lists every name it may have, and a body that is a list is an array with the shape of its items, and the CLI checks a list body against it before sending it). The options that set one field of the body are left to `body`.
- `output` is there for a list answer only, and then only as far as the generator keeps it: the fields that a table shows by default (without their types), and the usual counts of a page (under `page` where the answer holds it there).
- Hand-written commands (`api`, `auth`, `config` and so on) are listed too, with their options; they have no HTTP method, path or output schema, and are never marked destructive.

## Using `wink` from agents

- `wink commands` and `wink schema` (see [above](#finding-commands-from-a-program)) are the CLI's counterpart to MCP `tools/list`.
- Ready-made agent skills ship with the binary: see [Agent skills](#agent-skills).
- `wink commands --mcp-tool <tool_name>` prints the command that replaces an MCP tool, with an example, and `wink commands --json` names those tools in `mcpTool`. The whole table, and the tools that have no command, are in [docs/mcp-migration.md](docs/mcp-migration.md).
- *Planned*: a copy of the skills in [wink-travel/wink-skills](https://github.com/wink-travel/wink-skills) ([#19](https://github.com/wink-travel/cli/issues/19)).

## Agent skills

`wink skills` installs the Wink agent skills for Claude Code and Codex. They are embedded in the binary, so they always match the `wink` that installed them. `wink-cli` is the core skill (sign-in, account, command discovery, safety, exit codes) and routes to eight domain skills: `wink-cli-rates`, `wink-cli-property`, `wink-cli-reservations`, `wink-cli-distribution`, `wink-cli-settings`, `wink-cli-analytics`, `wink-cli-studio` and `wink-cli-publish`. With no names, `install` handles all nine and `update` refreshes only the ones already installed (it never adds a new one); name one to handle only it.

```sh
wink skills install   # write the skills for each client
wink skills update    # bring installed skills up to the version in this binary
wink skills list      # show what is installed, per client and scope
wink skills path wink-cli   # the directories it is installed in
```

- `--client claude|codex|all` picks the client (default `all`).
- `--scope user|project` picks where to install (default `user`). Project scope uses the nearest ancestor directory that has a `.git`, else the working directory, and is refused when that is your home directory.
- Codex reads user-scope skills from `~/.agents/skills` and project skills from `.agents/skills`; Claude Code from `~/.claude/skills` and `.claude/skills`.
- With `--client all` at user scope a client that is not installed (no `~/.claude`, no `~/.codex`) is skipped, not created. An explicit `--client` always writes.
- A manifest records what `wink` wrote. A skill that was edited since is refused with exit 2 unless you pass `--force`. A symlink or a file in the way is never overwritten, even with `--force`. An install written by a newer `wink` is refused with a message to upgrade `wink`.
- An I/O error at one destination is reported as `failed` (exit 1); the other destinations are still tried and every result is printed.

## Verifying a download

Each release carries `checksums.txt`, its signature `checksums.txt.bundle`, and one SBOM (`*.sbom.json`, SPDX) per archive. The signature is made with the project's cosign key, whose public half is [`cosign.pub`](cosign.pub) in this repository (check it against the file at the release tag). Releases are built on Bamboo, which has no GitHub OIDC, so the signing is key-based, not keyless, and nothing is written to a public transparency log.

```bash
cosign verify-blob --key cosign.pub --bundle checksums.txt.bundle --insecure-ignore-tlog checksums.txt
sha256sum --check --ignore-missing checksums.txt   # shasum -a 256 -c on macOS
```

`--insecure-ignore-tlog` only says that no transparency-log entry is looked for; the signature itself is checked against the key. The container image is signed the same way:

```bash
cosign verify --key cosign.pub --insecure-ignore-tlog ghcr.io/wink-travel/cli:<version>
```

## Development

Requires Go 1.26+. The lint, vulnerability and packaging tools are pinned in `tools/go.mod`, so there is nothing else to install for them. Install [git-cliff](https://git-cliff.org) to run the release tests.

```bash
make build      # build ./bin/wink
make test       # unit tests with -race
make lint       # golangci-lint
make vuln       # govulncheck
make ci         # everything a change must pass
make snapshot   # cross-compiled archives in dist/
make specs      # refresh the vendored OpenAPI specs in specs/
make generate   # rewrite internal/cmd/generated/, docs/mcp-migration.md and its copy in the wink-cli skill from specs/
make docs       # rewrite the command reference in docs/commands/
```

The OpenAPI specs in `specs/` are copies of the [downloads on wink.travel](https://wink.travel/api/overview/#downloads), kept byte for byte, one file for each REST group. The partner API is gRPC and is left out. `specs/SOURCE.json` records their version and a checksum of each. `make specs` fetches them again, writes nothing unless all of them pass its checks and something changed, and lists the operations that were added, removed, renamed or moved.

## Contributing and security

Issues and pull requests are welcome. Please report security vulnerabilities privately through GitHub's **Report a vulnerability** button on this repository, not in a public issue.

## License

[Apache 2.0](LICENSE)
