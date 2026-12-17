<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference geo-location

Geo location operations

```text
wink reference geo-location [command]
```

Options:

```text
  -h, --help[=true|false]   help for geo-location
```


## wink reference geo-location show-user-location

Resolve the approximate geographic location and timezone of the API caller based on their IP address

```text
wink reference geo-location show-user-location [flags]
```

```text
Resolve the approximate geographic location and timezone of the API caller based on their IP address.

GET /api/location
```

Examples:

```text
  wink reference geo-location show-user-location
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-user-location
```


## wink reference geo-location show-user-location2

Legacy endpoint that returns a fixed status string

```text
wink reference geo-location show-user-location2 [flags]
```

```text
Legacy endpoint that returns a fixed status string. Prefer /api/location for full location details.

GET /api/location2
```

Examples:

```text
  wink reference geo-location show-user-location2
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-user-location2
```
