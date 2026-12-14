<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference country

Country operations

```text
wink reference country [command]
```

Options:

```text
  -h, --help[=true|false]   help for country
```


## wink reference country list

Returns all supported countries as lightweight records, sorted by country name

```text
wink reference country list [flags]
```

```text
Returns all supported countries as lightweight records, sorted by country name. Open reference data requiring no authentication.

GET /reference-data/country/list
```

Examples:

```text
  wink reference country list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```
