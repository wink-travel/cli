# Using wink from agents

## Skills

Agent skills for Claude Code and Codex are built into `wink`, so they match the version that installed them.

```bash
wink skills install   # write the skills for each client
wink skills update    # bring installed skills up to date
wink skills list      # what is installed, per client and scope
```

`--client claude|codex|all` picks the client and `--scope user|project` where to install.

## Finding commands

Both work logged out. Use them rather than reading `--help` text.

```bash
wink commands --json                       # every command, with its HTTP method and path
wink commands --group extranet             # one group
wink commands --search "cancel a booking"  # best match first
wink schema extranet activity create       # JSON Schema of its arguments, flags and body
wink commands --mcp-tool <tool_name>       # the command that replaces an MCP tool
```

`wink schema` describes the answer of list commands only.

If you know the platform through its MCP server, [the migration table](mcp-migration.md) lists the command for each tool.

## Signing in

On a developer machine, `wink auth login` writes one JSON line to standard error with the code and address to pass on to a person, and waits. Unattended agents use a [machine client](authentication.md#machine-clients).

```bash
wink auth status -o json
wink account current
```

## Changing things safely

- `--dry-run` prints the request and sends nothing. It works logged out. The body it shows may hold secrets you gave it.
- Commands that are hard to undo ask first. Without a terminal they refuse (exit 2) unless given `--yes` or `WINK_ASSUME_YES=true`. Pass `--yes` deliberately, not by habit.
- `wink api` never asks, and neither does a command that is not one of those: both run at once.
- A command that changes data and gets no answer may still have been carried out: look before sending it again.

```bash
wink webhooks create --data @webhook.json --dry-run
```

## Output

Output is JSON when standard output is not a terminal, unless `WINK_OUTPUT` or the profile sets another format: pass `-o json` to be sure. Errors go to standard error, and [exit codes](output-and-exit-codes.md#exit-codes) are stable.
