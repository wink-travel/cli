<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink property

The property of the account, in short

```text
wink property [command]
```

Options:

```text
  -h, --help[=true|false]   help for property
```


## wink property get

Show the property of the account

```text
wink property get [flags]
```

```text
Show the property of the account.

A shortcut for "wink extranet property show-hotel-by-manager": the same request, and the same question before anything that is hard to undo.

Loads the full property record for the given managing-entity identifier, failing with 404 when no match exists.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property
```

Examples:

```text
  wink property get
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for get
```
