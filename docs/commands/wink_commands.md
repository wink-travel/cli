<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink commands

List every command, for a program to read

```text
wink commands [flags]
```

```text
List every command with what it does, whether it acts on an account, whether it asks before it
runs, and the HTTP method and path it calls. Piped, the list is JSON. --search ranks the commands
on their names and descriptions, so a command can be found without knowing the tree. --mcp-tool
gives the command that replaces a tool of the Wink MCP servers, with an example.
```

Examples:

```text
  wink commands --json
  wink commands --group extranet
  wink commands --search "cancel a booking"
  wink commands --mcp-tool shopping_cart_get
```

Options:

```text
      --group string        only the commands of this group, such as extranet
  -h, --help[=true|false]   help for commands
      --json[=true|false]   write JSON, whatever the destination
      --mcp-tool string     only the command that replaces this MCP tool, with an example
      --search string       only the commands that match these words, best first
```
