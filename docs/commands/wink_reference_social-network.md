<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference social-network

Social network operations

```text
wink reference social-network [command]
```

Options:

```text
  -h, --help[=true|false]   help for social-network
```


## wink reference social-network list

Lists the supported social network types as identifier/label pairs (e.g., FACEBOOK/Facebook, INSTAGRAM/Instagram)

```text
wink reference social-network list [flags]
```

```text
Lists the supported social network types as identifier/label pairs (e.g., FACEBOOK/Facebook, INSTAGRAM/Instagram). Use these values in pickers and form dropdowns where users specify their social media profile information.

GET /reference-data/social/list
```

Examples:

```text
  wink reference social-network list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```
