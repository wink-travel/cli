<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings asset

Asset operations

```text
wink settings asset [command]
```

Options:

```text
  -h, --help[=true|false]   help for asset
```


## wink settings asset remove-logo

Removes the logo from a managing entity and deletes the asset from the Wink CDN

```text
wink settings asset remove-logo [flags]
```

```text
Removes the logo from a managing entity and deletes the asset from the Wink CDN.

DELETE /api/managing-entity/{managingEntityIdentifier}/logo
```

Examples:

```text
  wink settings asset remove-logo
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-logo
```


## wink settings asset remove-profile-picture

Removes the profile picture from a managing entity and deletes the asset from the Wink CDN

```text
wink settings asset remove-profile-picture [flags]
```

```text
Removes the profile picture from a managing entity and deletes the asset from the Wink CDN.

DELETE /api/managing-entity/{managingEntityIdentifier}/profile-picture
```

Examples:

```text
  wink settings asset remove-profile-picture
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-profile-picture
```


## wink settings asset update-logo

Updates managing entity logo

```text
wink settings asset update-logo [flags]
```

```text
Updates managing entity logo. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/logo
```

Examples:

```text
  wink settings asset update-logo --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-logo
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings asset update-profile-picture

Updates managing entity profile picture

```text
wink settings asset update-profile-picture [flags]
```

```text
Updates managing entity profile picture. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/profile-picture
```

Examples:

```text
  wink settings asset update-profile-picture --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-profile-picture
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
