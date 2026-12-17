# Output and exit codes

## Formats

`-o json|yaml|table|text` picks the format. JSON is the default when standard output is not a terminal, so scripts and agents get structured output without asking for it. A format set with `WINK_OUTPUT` or in the profile replaces that default.

```bash
wink webhooks list -o json
wink webhooks list --jq '.'
wink extranet rate-plan list --template '{{range .}}{{.name}}{{"\n"}}{{end}}'
wink extranet rate-plan list -o table --columns name
```

`--jq` filters the output and `--template` formats it with a Go template. `--columns` picks table columns. `--no-color`, `NO_COLOR` and `CLICOLOR_FORCE` control colour. `wink api` writes other kinds of answer, such as CSV or PDF, as they come.

Answers are printed as the platform sends them and **may hold secrets or personal data**: take care where they go.

Errors go to standard error, in the same format as the output.

## Lists

Without `--paginate` a command shows one page. Where a command has the option, it fetches every page and shows one answer with all the items in `content`. If a page fails, nothing is shown. The [command reference](commands/README.md) shows which commands have it.

```bash
wink api '/api/booking/list?size=50' --paginate --jq '.content[]'
```

## Exit codes

Exit codes are stable, so a caller can branch on them without parsing error text. `wink help exit-codes` prints them.

| Code | Meaning |
| --- | --- |
| 0 | success |
| 1 | general error |
| 2 | usage or validation error |
| 3 | authentication required (log in again) |
| 4 | forbidden: not a member of that account, or a missing scope |
| 5 | not found |
| 6 | rate limited |
| 7 | server error |

## Retries and timeouts

- `--timeout` is the time allowed for one request, with every retry and wait in it. The default is `60s`.
- `GET` and `HEAD` are retried when the server is busy or the connection fails. A timeout is not retried.
- `PUT` and `DELETE` are retried only when the server certainly did nothing. `POST` and `PATCH` are never retried.
- If a write fails otherwise, check whether it happened before running it again.
- `--debug` traces requests and responses to standard error, without bodies. Read a trace before sharing it.
