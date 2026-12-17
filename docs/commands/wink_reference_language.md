<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference language

Language operations

```text
wink reference language [command]
```

Options:

```text
  -h, --help[=true|false]   help for language
```


## wink reference language list

(deprecated) Returns the complete list of languages the platform supports

```text
wink reference language list [flags]
```

```text
Deprecated by the platform.

Returns the complete list of languages the platform supports. Each language includes ISO 639-1/639-3 codes, ISO 3166-1 country codes, and localized display names in the target language. Derived from the platform configuration.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** The supported-language list is now published as a static reference at https://wink.travel/developers/taxonomy. Hardcode the tags from there rather than fetching them.

GET /reference-data/language/list
```

Examples:

```text
  wink reference language list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```
