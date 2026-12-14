<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink social connection

Connection operations

```text
wink social connection [command]
```

Options:

```text
  -h, --help[=true|false]   help for connection
```


## wink social connection remove-managed-social-settings-connection

Disconnects the specified social platform from the managing entity's managed social settings

```text
wink social connection remove-managed-social-settings-connection [flags]
```

```text
Disconnects the specified social platform from the managing entity's managed social settings.

PATCH /api/managing-entity/{managingEntityIdentifier}/social/connection
```

Examples:

```text
  wink social connection remove-managed-social-settings-connection --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-managed-social-settings-connection
      --platform text          field platform of the body: text; one of WINK_LINKS, FACEBOOK, INSTAGRAM (required)
```
