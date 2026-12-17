<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference geo-data

Geo data operations

```text
wink reference geo-data [command]
```

Options:

```text
  -h, --help[=true|false]   help for geo-data
```


## wink reference geo-data list-cities-by-name

Return all cities whose name matches the given search term, as lightweight geo records with coordinates, geoname identifiers, and timezone information

```text
wink reference geo-data list-cities-by-name <search-term> [flags]
```

```text
Return all cities whose name matches the given search term, as lightweight geo records with coordinates, geoname identifiers, and timezone information.

GET /reference-data/geo-ip/city/{searchTerm}
```

Examples:

```text
  wink reference geo-data list-cities-by-name <search-term>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-cities-by-name
```


## wink reference geo-data list-continents

Return the seven continents as ISO 3166-1 code / name pairs for use in location-selection dropdowns and filters

```text
wink reference geo-data list-continents [flags]
```

```text
Return the seven continents as ISO 3166-1 code / name pairs for use in location-selection dropdowns and filters.

GET /reference-data/geo-ip/continent/list
```

Examples:

```text
  wink reference geo-data list-continents
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-continents
```


## wink reference geo-data list-geo-ip-countries

Return all 249 supported countries with their GeoNames identifiers, ISO 3166-1 codes, and continent grouping for location-selection workflows

```text
wink reference geo-data list-geo-ip-countries [flags]
```

```text
Return all 249 supported countries with their GeoNames identifiers, ISO 3166-1 codes, and continent grouping for location-selection workflows.

GET /reference-data/geo-ip/country/list
```

Examples:

```text
  wink reference geo-data list-geo-ip-countries
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-geo-ip-countries
```


## wink reference geo-data list-geo-ip-timezones

Return the full list of 600+ supported IANA time-zone identifiers for use in location-aware scheduling and UI dropdowns

```text
wink reference geo-data list-geo-ip-timezones [flags]
```

```text
Return the full list of 600+ supported IANA time-zone identifiers for use in location-aware scheduling and UI dropdowns.

GET /reference-data/geo-ip/timezone/list
```

Examples:

```text
  wink reference geo-data list-geo-ip-timezones
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-geo-ip-timezones
```


## wink reference geo-data list-matching-cities

Returns cities and islands whose name phonetically matches the supplied term using a sounds-like search

```text
wink reference geo-data list-matching-cities [flags]
```

```text
Returns cities and islands whose name phonetically matches the supplied term using a sounds-like search.

GET /reference-data/geo/city/search
```

Examples:

```text
  wink reference geo-data list-matching-cities --term <term>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-matching-cities
      --term text              query parameter term: text (required)
```


## wink reference geo-data show-geo-name-by-id

Returns a single geo-name by its GeoNames identifier, throwing 404 if none exists

```text
wink reference geo-data show-geo-name-by-id <geo-name> [flags]
```

```text
Returns a single geo-name by its GeoNames identifier, throwing 404 if none exists.

GET /reference-data/geo/{geoNameId}
```

Examples:

```text
  wink reference geo-data show-geo-name-by-id <geo-name>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-geo-name-by-id
```
