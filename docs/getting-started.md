# Getting started

`wink` is the command-line interface for the [Wink Platform](https://wink.travel). It is a work in progress: every detail may change before v1.0.

Guides: getting started · [authentication](authentication.md) · [accounts and profiles](accounts-and-profiles.md) · [output and exit codes](output-and-exit-codes.md) · [agents](agents.md). Every command is in the [command reference](commands/README.md).

## Install

With Homebrew, on macOS and Linux, which also installs tab completion for bash, zsh and fish:

```bash
brew install wink-travel/tap/wink-cli
```

With Go 1.26 or later:

```bash
go install github.com/wink-travel/cli/cmd/wink@latest
```

`go install` puts `wink` in `$(go env GOPATH)/bin` (or `$GOBIN`), which has to be on your `PATH`.

Or download the archive for your system (macOS, Linux and Windows, `amd64` and `arm64`) from the [latest release](https://github.com/wink-travel/cli/releases/latest). The README says how to [verify a download](../README.md#verifying-a-download).

A container image takes a [machine client](authentication.md#machine-clients) from the environment:

```bash
docker run --rm -e WINK_CLIENT_ID -e WINK_CLIENT_SECRET ghcr.io/wink-travel/cli:latest account list
```

## Sign in and pick an account

```bash
wink auth login                       # opens your browser; you approve
wink account list                     # the accounts you can act on
wink account select "Hotel Example"   # by name, id or uniqueId
```

## Run commands

```bash
wink webhooks list                        # of the selected account
wink extranet rate-plan list -o table
wink extranet rate-plan list --jq '.[].name'
wink api /api/profile                     # any operation, by its path
```

Commands are named `wink <group> <resource> <verb>`. Add `--help` to a group, a resource or a command to see what there is. To find a command by what it does:

```bash
wink commands --search "cancel a booking"
```

Before you change anything, look at the request with `--dry-run`, which sends nothing:

```bash
wink webhooks create --data @webhook.json --dry-run
```
