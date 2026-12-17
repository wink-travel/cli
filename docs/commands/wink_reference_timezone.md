<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference timezone

Timezone operations

```text
wink reference timezone [command]
```

Options:

```text
  -h, --help[=true|false]   help for timezone
```


## wink reference timezone list

Returns every available timezone formatted with its GMT offset (e.g. "GMT+7:00"), one entry per distinct offset

```text
wink reference timezone list [flags]
```

```text
Returns every available timezone formatted with its GMT offset (e.g. "GMT+7:00"), one entry per distinct offset.

GET /reference-data/timezone/list
```

Examples:

```text
  wink reference timezone list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink reference timezone list-for-name

Returns timezones whose full English display name starts with the supplied city path variable (case-insensitive); yields an empty list when the city is blank

```text
wink reference timezone list-for-name <city> [flags]
```

```text
Returns timezones whose full English display name starts with the supplied city path variable (case-insensitive); yields an empty list when the city is blank.

GET /reference-data/timezone/city/{city}
```

Examples:

```text
  wink reference timezone list-for-name <city>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-for-name
```
