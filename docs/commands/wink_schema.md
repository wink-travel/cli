<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink schema

Show the JSON Schema of what a command takes and answers

```text
wink schema <command>... [flags]
```

```text
Show a JSON Schema (2020-12) for the arguments, options and body of one command and, where the
spec describes it, for its answer. Name the command as you would run it. The options that every
command takes (--profile, --account, -o and so on) are not repeated.
```

Examples:

```text
  wink schema extranet activity create
```

Options:

```text
  -h, --help[=true|false]   help for schema
```
