<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings meta

Meta operations

```text
wink settings meta [command]
```

Options:

```text
  -h, --help[=true|false]   help for meta
```


## wink settings meta show-facebook-connect-url

Shows where the user allows Wink to use their pages on Facebook

```text
wink settings meta show-facebook-connect-url [flags]
```

```text
Shows where the user allows Wink to use their pages on Facebook. Good for one hour.

GET /api/managing-entity/{managingEntityIdentifier}/social-network/facebook/connect-url
```

Examples:

```text
  wink settings meta show-facebook-connect-url
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-facebook-connect-url
```


## wink settings meta show-instagram-connect-url

Shows where the user allows Wink to use their pages on Instagram

```text
wink settings meta show-instagram-connect-url [flags]
```

```text
Shows where the user allows Wink to use their pages on Instagram. Good for one hour.

GET /api/managing-entity/{managingEntityIdentifier}/social-network/instagram/connect-url
```

Examples:

```text
  wink settings meta show-instagram-connect-url
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-instagram-connect-url
```
