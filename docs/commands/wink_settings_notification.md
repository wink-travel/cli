<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings notification

Notification operations

```text
wink settings notification [command]
```

Options:

```text
  -h, --help[=true|false]   help for notification
```


## wink settings notification list

List the notifications addressed to a given managing entity, newest first

```text
wink settings notification list [flags]
```

```text
List the notifications addressed to a given managing entity, newest first.

GET /api/managing-entity/{managingEntityIdentifier}/message/list
```

Examples:

```text
  wink settings notification list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink settings notification remove

Permanently remove a notification belonging to the given managing entity by its identifier

```text
wink settings notification remove <message> [flags]
```

```text
Permanently remove a notification belonging to the given managing entity by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/message/{messageIdentifier}
```

Examples:

```text
  wink settings notification remove <message>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink settings notification show

Retrieve a single notification belonging to the given managing entity by its identifier

```text
wink settings notification show <message> [flags]
```

```text
Retrieve a single notification belonging to the given managing entity by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/message/{messageIdentifier}
```

Examples:

```text
  wink settings notification show <message>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink settings notification show-unread-message-count

Return how many of the given managing entity's notifications are unread

```text
wink settings notification show-unread-message-count [flags]
```

```text
Return how many of the given managing entity's notifications are unread.

GET /api/managing-entity/{managingEntityIdentifier}/message/count
```

Examples:

```text
  wink settings notification show-unread-message-count
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-unread-message-count
```
