<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink user notification

Notification operations

```text
wink user notification [command]
```

Options:

```text
  -h, --help[=true|false]   help for notification
```


## wink user notification list-all-notifications

List the authenticated user's own notifications, newest first

```text
wink user notification list-all-notifications [flags]
```

```text
List the authenticated user's own notifications, newest first.

GET /api/message/list
```

Examples:

```text
  wink user notification list-all-notifications
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-all-notifications
```


## wink user notification remove

Permanently remove a single notification by its identifier

```text
wink user notification remove <message> [flags]
```

```text
Permanently remove a single notification by its identifier.

DELETE /api/message/{messageIdentifier}
```

Examples:

```text
  wink user notification remove <message>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink user notification show

Retrieve a single notification by its identifier

```text
wink user notification show <message> [flags]
```

```text
Retrieve a single notification by its identifier.

GET /api/message/{messageIdentifier}
```

Examples:

```text
  wink user notification show <message>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink user notification show-unread-message-count

Return how many of the authenticated user's own notifications are unread

```text
wink user notification show-unread-message-count [flags]
```

```text
Return how many of the authenticated user's own notifications are unread.

GET /api/message/count
```

Examples:

```text
  wink user notification show-unread-message-count
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-unread-message-count
```
