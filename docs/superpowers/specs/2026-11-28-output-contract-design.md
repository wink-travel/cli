# Output formats and exit codes (#4): design

Status: approved 2026-11-28. Issue: https://github.com/wink-travel/cli/issues/4

## Intent
Agents and scripts need predictable output and exit codes they can branch on. The contract is fixed before there are hundreds of commands.

## Approaches
- **Chosen:** commands return data; one shared layer renders it and chooses the exit code.
- Rejected: each command formats its own output with shared helpers. It drifts once commands are generated.

## Parts
- `internal/output`: `json`, `yaml`, `table`, `text`, plus `--jq`, `--template`, `--columns`, `--no-color`.
- `internal/clierr`: error with exit code, status, title, detail; HTTP status mapping used later by #3.
- `cmd/wink`: the one place that exits. Help topic `wink help exit-codes`.
- Libraries: `gojq`, `go.yaml.in/yaml/v3`, `golang.org/x/term`; tables use the standard library.

## Behaviour
- Piped output defaults to `json`; on a terminal, `table` for lists and `text` for single objects.
- Exit codes: 0 success, 1 general, 2 usage/validation, 3 authentication, 4 forbidden, 5 not found, 6 rate limited, 7 server.
- `CLICOLOR_FORCE` forces colour for `table` and `text` only, never `json` or `yaml`. `NO_COLOR` and `--no-color` override it.
- `wink version | cat` prints JSON. `wink --version` and `wink version` on a terminal stay one plain line.
- Errors go to stderr and follow the output format.
- `--jq` prints strings unquoted. With `--template`, `table` or `text` it is a usage error.
- `--jq` cannot read environment variables.
- Control characters are stripped from `table` and `text`.
- Large IDs keep every digit.
- Unknown commands and bad flags exit 2.

## Left for later
`WINK_OUTPUT` and profile defaults (#2); parsing the API's error responses (#3). Table columns come from the data until response schemas exist.

## Testing
Tests first; golden files per format for a list and a single object; exit-code mapping; a piped run of the built binary.
