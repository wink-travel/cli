<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference ota

Ota operations

```text
wink reference ota [command]
```

Options:

```text
  -h, --help[=true|false]   help for ota
```


## wink reference ota list-available-codes-for-category

(deprecated) List every OTA code belonging to the requested category as code/name pairs

```text
wink reference ota list-available-codes-for-category <category> [flags]
```

```text
Deprecated by the platform.

List every OTA code belonging to the requested category as code/name pairs. Common categories include LOC (location), RTS (room type status), and RRC (room rate code).

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** The OTA vocabulary is now published as a static reference at https://wink.travel/developers/taxonomy. Hardcode the codes from there rather than fetching them.

GET /reference-data/ota/{category}
```

Examples:

```text
  wink reference ota list-available-codes-for-category <category>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-available-codes-for-category
```


## wink reference ota list-available-ota-categories

(deprecated) List the supported OTA code categories as code/name pairs

```text
wink reference ota list-available-ota-categories [flags]
```

```text
Deprecated by the platform.

List the supported OTA code categories as code/name pairs. Categories represent groupings of OTA codes (e.g., LOC for location codes, RTS for room type status).

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** The OTA vocabulary is now published as a static reference at https://wink.travel/developers/taxonomy. Hardcode the codes from there rather than fetching them.

GET /reference-data/ota/list
```

Examples:

```text
  wink reference ota list-available-ota-categories
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-available-ota-categories
```
