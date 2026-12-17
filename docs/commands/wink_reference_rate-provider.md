<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference rate-provider

Rate provider operations

```text
wink reference rate-provider [command]
```

Options:

```text
  -h, --help[=true|false]   help for rate-provider
```


## wink reference rate-provider list-channel-managers

Returns all channel managers / rate providers available on Wink as identifier/name pairs

```text
wink reference rate-provider list-channel-managers [flags]
```

```text
Returns all channel managers / rate providers available on Wink as identifier/name pairs.

GET /reference-data/channel-manager/list
```

Examples:

```text
  wink reference rate-provider list-channel-managers
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-channel-managers
```
