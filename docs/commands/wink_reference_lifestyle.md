<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference lifestyle

Lifestyle operations

```text
wink reference lifestyle [command]
```

Options:

```text
  -h, --help[=true|false]   help for lifestyle
```


## wink reference lifestyle list

Returns the full set of supported traveler lifestyles as identifier/label key-value pairs (e.g., LIFESTYLE\_ADVENTURE/Adventure, LIFESTYLE\_LUXURY/Luxury)

```text
wink reference lifestyle list [flags]
```

```text
Returns the full set of supported traveler lifestyles as identifier/label key-value pairs (e.g., LIFESTYLE_ADVENTURE/Adventure, LIFESTYLE_LUXURY/Luxury). Use these in search filters and preference pickers to help travelers find properties aligned with their travel style. Open reference data requiring no authentication.

GET /reference-data/lifestyle/list
```

Examples:

```text
  wink reference lifestyle list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```
