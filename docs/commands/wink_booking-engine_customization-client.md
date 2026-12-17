<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine customization-client

Customization client operations

```text
wink booking-engine customization-client [command]
```

Options:

```text
  -h, --help[=true|false]   help for customization-client
```


## wink booking-engine customization-client show-customization-by-id

Resolves the affiliate's client configuration from a specific customization record identifier

```text
wink booking-engine customization-client show-customization-by-id <identifier> [flags]
```

```text
Resolves the affiliate's client configuration from a specific customization record identifier.

GET /api/public/configuration/{identifier}
```

Examples:

```text
  wink booking-engine customization-client show-customization-by-id <identifier>
```

Options:

```text
      --affiliate-customization-id text   query parameter affiliateCustomizationId: text
      --dry-run[=true|false]              show the request that would be sent, and send nothing
  -h, --help[=true|false]                 help for show-customization-by-id
```


## wink booking-engine customization-client show-customization-by-url-name

Resolves the affiliate's client configuration using the company's URL slug

```text
wink booking-engine customization-client show-customization-by-url-name <url-name> [flags]
```

```text
Resolves the affiliate's client configuration using the company's URL slug.

GET /api/public/configuration/url-name/{urlName}
```

Examples:

```text
  wink booking-engine customization-client show-customization-by-url-name <url-name>
```

Options:

```text
      --affiliate-customization-id text   query parameter affiliateCustomizationId: text
      --dry-run[=true|false]              show the request that would be sent, and send nothing
  -h, --help[=true|false]                 help for show-customization-by-url-name
```
