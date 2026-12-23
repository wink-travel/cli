<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink analytics

Analytics, in short

```text
wink analytics [command]
```

Options:

```text
  -h, --help[=true|false]   help for analytics
```


## wink analytics overview

Show the sales metrics of the property

```text
wink analytics overview [flags]
```

```text
Show the sales metrics of the property.

A shortcut for "wink extranet booking show-overview": the same request, and the same question before anything that is hard to undo.

Returns grouped sales metrics summarising the property's bookings for dashboard display.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/overview
```

Examples:

```text
  wink analytics overview
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for overview
```
