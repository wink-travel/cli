<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine network-grid

Network grid operations

```text
wink booking-engine network-grid [command]
```

Options:

```text
  -h, --help[=true|false]   help for network-grid
```


## wink booking-engine network-grid search-by-city

Returns a page of the properties in or around a city that are offered to the Wink Network, ordered by the requested sort

```text
wink booking-engine network-grid search-by-city [flags]
```

```text
Returns a page of the properties in or around a city that are offered to the Wink Network, ordered by the requested sort. Each property carries `priceBand`, the Wink Network's indicative band: the cheapest and dearest night (2 adults, one to three nights) the engine priced over seven consecutive check-in dates starting 21 days out, from the Network's stored band, only for dates that were bookable then. It is absent when the Network has no band. Prices are indicative only.

POST /api/public/network/grid/city
```

Examples:

```text
  wink booking-engine network-grid search-by-city --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
      --geo-name-id text        query parameter geoNameId: text
  -h, --help[=true|false]       help for search-by-city
      --language text           field language of the body: text
      --page number             field page of the body: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             field size of the body: a whole number
      --sort text               field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW
      --url-name text           query parameter urlName: text
```


## wink booking-engine network-grid search-by-country

Returns a page of the properties within a country that are offered to the Wink Network, ordered by the requested sort

```text
wink booking-engine network-grid search-by-country [flags]
```

```text
Returns a page of the properties within a country that are offered to the Wink Network, ordered by the requested sort. Each property carries `priceBand`, the Wink Network's indicative band: the cheapest and dearest night (2 adults, one to three nights) the engine priced over seven consecutive check-in dates starting 21 days out, from the Network's stored band, only for dates that were bookable then. It is absent when the Network has no band. Prices are indicative only.

POST /api/public/network/grid/country
```

Examples:

```text
  wink booking-engine network-grid search-by-country --country-code <country-code> --data @body.json
```

Options:

```text
      --country-code text       query parameter countryCode: text (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-by-country
      --language text           field language of the body: text
      --page number             field page of the body: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             field size of the body: a whole number
      --sort text               field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW
```


## wink booking-engine network-grid search-global

Returns a page of the best property of each country among those offered to the Wink Network, ordered by the requested sort; a default result set before any search term is entered

```text
wink booking-engine network-grid search-global [flags]
```

```text
Returns a page of the best property of each country among those offered to the Wink Network, ordered by the requested sort; a default result set before any search term is entered. Each property carries `priceBand`, the Wink Network's indicative band: the cheapest and dearest night (2 adults, one to three nights) the engine priced over seven consecutive check-in dates starting 21 days out, from the Network's stored band, only for dates that were bookable then. It is absent when the Network has no band. Prices are indicative only.

POST /api/public/network/grid/global
```

Examples:

```text
  wink booking-engine network-grid search-global --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-global
      --language text           field language of the body: text
      --page number             field page of the body: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             field size of the body: a whole number
      --sort text               field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW
```
