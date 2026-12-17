<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference property

Property operations

```text
wink reference property [command]
```

Options:

```text
  -h, --help[=true|false]   help for property
```


## wink reference property show-hotel-names

Find active properties whose name matches the search term, returned as id/name pairs for selectors

```text
wink reference property show-hotel-names <name> [flags]
```

```text
Find active properties whose name matches the search term, returned as id/name pairs for selectors.

GET /reference-data/lookup/property/{name}
```

Examples:

```text
  wink reference property show-hotel-names <name>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-hotel-names
```
