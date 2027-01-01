<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine lookup

Lookup operations

```text
wink booking-engine lookup [command]
```

Options:

```text
  -h, --help[=true|false]   help for lookup
```


## wink booking-engine lookup list-search-suggestions

Returns matching hotels, cities, countries, and attractions for the given search term, filtered by the managing entity

```text
wink booking-engine lookup list-search-suggestions [flags]
```

```text
Returns matching hotels, cities, countries, and attractions for the given search term, filtered by the managing entity. Matches names beginning with the term, case-insensitively. The term must be at least 3 characters, and at most 50 suggestions are returned, ordered by name.

GET /api/public/{managingEntityIdentifier}/search
```

Examples:

```text
  wink booking-engine lookup list-search-suggestions --term <term>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-search-suggestions
      --term text              query parameter term: text (required)
```


## wink booking-engine lookup list-search-suggestions-across-network

Returns matching hotels, cities, countries, and attractions for the given search term, without an owner

```text
wink booking-engine lookup list-search-suggestions-across-network [flags]
```

```text
Returns matching hotels, cities, countries, and attractions for the given search term, without an owner. Matches names beginning with the term, case-insensitively. The term must be at least 3 characters, and at most 50 suggestions are returned, ordered by name.

GET /api/public/lookup/search
```

Examples:

```text
  wink booking-engine lookup list-search-suggestions-across-network --term <term>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-search-suggestions-across-network
      --term text              query parameter term: text (required)
```


## wink booking-engine lookup list-searchable-cities

(deprecated) Returns the distinct cities of the properties you can find: value is the GeoNames id, label the city name, sorted by label

```text
wink booking-engine lookup list-searchable-cities [flags]
```

```text
Deprecated by the platform.

Returns the distinct cities of the properties you can find: value is the GeoNames id, label the city name, sorted by label.

GET /api/public/{managingEntityIdentifier}/search/city/list
```

Examples:

```text
  wink booking-engine lookup list-searchable-cities
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-cities
```


## wink booking-engine lookup list-searchable-continents

(deprecated) Returns the distinct continents of the properties you can find, as value/label pairs sorted by label

```text
wink booking-engine lookup list-searchable-continents [flags]
```

```text
Deprecated by the platform.

Returns the distinct continents of the properties you can find, as value/label pairs sorted by label.

GET /api/public/{managingEntityIdentifier}/search/continent/list
```

Examples:

```text
  wink booking-engine lookup list-searchable-continents
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-continents
```


## wink booking-engine lookup list-searchable-countries

(deprecated) Returns the distinct countries of the properties you can find: value is the GeoNames id, label the ISO country code, sorted by label

```text
wink booking-engine lookup list-searchable-countries [flags]
```

```text
Deprecated by the platform.

Returns the distinct countries of the properties you can find: value is the GeoNames id, label the ISO country code, sorted by label.

GET /api/public/{managingEntityIdentifier}/search/country/list
```

Examples:

```text
  wink booking-engine lookup list-searchable-countries
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-countries
```


## wink booking-engine lookup search-by-filters

(deprecated) Returns a page of properties with best prices matching the same filters a saved search stores: region, categories, amenities, stars, review rating, property name, or a point with a radius

```text
wink booking-engine lookup search-by-filters [flags]
```

```text
Deprecated by the platform.

Returns a page of properties with best prices matching the same filters a saved search stores: region, categories, amenities, stars, review rating, property name, or a point with a radius. `filters.showDirectOnly` limits results to properties you hold a direct sales channel with.

POST /api/public/{managingEntityIdentifier}/search/filtered
```

Examples:

```text
  wink booking-engine lookup search-by-filters --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-by-filters
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine lookup search-by-geo-location

(deprecated) Returns a page of properties with best prices near a point or within map bounds; populate either \`request.userSession.location\` or \`request.userSession.bounds\`

```text
wink booking-engine lookup search-by-geo-location [flags]
```

```text
Deprecated by the platform.

Returns a page of properties with best prices near a point or within map bounds; populate either `request.userSession.location` or `request.userSession.bounds`.

POST /api/public/{managingEntityIdentifier}/search/geo
```

Examples:

```text
  wink booking-engine lookup search-by-geo-location --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-by-geo-location
      --page number                     field page of the body: a whole number
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number
```


## wink booking-engine lookup search-by-saved-list

(deprecated) Returns a page of properties with best prices matching a saved search (dynamic list) that belongs to this managing entity

```text
wink booking-engine lookup search-by-saved-list <dynamic-list> [flags]
```

```text
Deprecated by the platform.

Returns a page of properties with best prices matching a saved search (dynamic list) that belongs to this managing entity. A list belonging to anyone else is not found.

POST /api/public/{managingEntityIdentifier}/search/list/{dynamicListIdentifier}
```

Examples:

```text
  wink booking-engine lookup search-by-saved-list <dynamic-list> --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-by-saved-list
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine lookup search-inventory-by-city

(deprecated) Returns a page of available properties with best prices located in or around the requested city

```text
wink booking-engine lookup search-inventory-by-city [flags]
```

```text
Deprecated by the platform.

Returns a page of available properties with best prices located in or around the requested city. With `supplySources` including AGGREGATOR, the first page also carries `supply`: the aggregator's hotels for the same city and stay, or the reason it was skipped. The city must then be given by geoNameId.

POST /api/public/{managingEntityIdentifier}/search/city
```

Examples:

```text
  wink booking-engine lookup search-inventory-by-city --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --geo-name-id text                field geoNameId of the body: text
  -h, --help[=true|false]               help for search-inventory-by-city
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --url-name text                   field urlName of the body: text
```


## wink booking-engine lookup search-latest

(deprecated) Returns the most recently added properties you can sell, newest first, with best prices

```text
wink booking-engine lookup search-latest [flags]
```

```text
Deprecated by the platform.

Returns the most recently added properties you can sell, newest first, with best prices.

POST /api/public/{managingEntityIdentifier}/search/latest
```

Examples:

```text
  wink booking-engine lookup search-latest --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-latest
      --page number                     field page of the body: a whole number (required)
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine lookup search-score-by-country

(deprecated) Returns a page of properties within a country, ordered by the requested scoring type

```text
wink booking-engine lookup search-score-by-country [flags]
```

```text
Deprecated by the platform.

Returns a page of properties within a country, ordered by the requested scoring type.

POST /api/public/{managingEntityIdentifier}/ranked/search/country
```

Examples:

```text
  wink booking-engine lookup search-score-by-country --data @body.json
```

Options:

```text
      --country-code text               field countryCode of the body: text (required)
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-score-by-country
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine lookup search-score-by-global

(deprecated) Returns a page of the best-scoring properties worldwide, ordered by the requested scoring type; useful as a default result set before any search terms are entered

```text
wink booking-engine lookup search-score-by-global [flags]
```

```text
Deprecated by the platform.

Returns a page of the best-scoring properties worldwide, ordered by the requested scoring type; useful as a default result set before any search terms are entered.

POST /api/public/{managingEntityIdentifier}/ranked/search/global
```

Examples:

```text
  wink booking-engine lookup search-score-by-global --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-score-by-global
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine lookup search-score-inventory-by-agency

(deprecated) Returns a page of properties represented by a given management agency, ordered by the requested scoring type

```text
wink booking-engine lookup search-score-inventory-by-agency [flags]
```

```text
Deprecated by the platform.

Returns a page of properties represented by a given management agency, ordered by the requested scoring type.

POST /api/public/{managingEntityIdentifier}/ranked/search/agency
```

Examples:

```text
  wink booking-engine lookup search-score-inventory-by-agency --data @body.json
```

Options:

```text
      --city-geo-name-id text           field cityGeoNameId of the body: text
      --city-url-name text              field cityUrlName of the body: text
      --country-code text               field countryCode of the body: text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-score-inventory-by-agency
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine lookup search-score-inventory-by-city

(deprecated) Returns a page of properties in or around a city, ordered by the requested scoring type

```text
wink booking-engine lookup search-score-inventory-by-city [flags]
```

```text
Deprecated by the platform.

Returns a page of properties in or around a city, ordered by the requested scoring type.

POST /api/public/{managingEntityIdentifier}/ranked/search/city
```

Examples:

```text
  wink booking-engine lookup search-score-inventory-by-city --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --geo-name-id text                field geoNameId of the body: text
  -h, --help[=true|false]               help for search-score-inventory-by-city
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
      --url-name text                   field urlName of the body: text
```


## wink booking-engine lookup show

Retrieves full details of a single lookup entry identified by its URL-friendly name and type

```text
wink booking-engine lookup show <url-name> [flags]
```

```text
Retrieves full details of a single lookup entry identified by its URL-friendly name and type. The type parameter disambiguates cases where the same destination appears in multiple lookup types (e.g., Bangkok as both CITY and ISLAND).

GET /api/public/{managingEntityIdentifier}/lookup/{urlName}
```

Examples:

```text
  wink booking-engine lookup show <url-name> --type <type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
      --type text              query parameter type: text; one of CITY, ISLAND, HOTEL, SPA, MEETING_ROOM, RESTAURANT, ATTRACTION, ACTIVITY, PLACE, COUNTRY (required)
```


## wink booking-engine lookup show-across-network

Retrieves full details of a single lookup entry identified by its URL-friendly name and type, without an owner

```text
wink booking-engine lookup show-across-network <url-name> [flags]
```

```text
Retrieves full details of a single lookup entry identified by its URL-friendly name and type, without an owner. A HOTEL is returned only when it is offered to the Wink network, otherwise 403.

GET /api/public/lookup/{urlName}
```

Examples:

```text
  wink booking-engine lookup show-across-network <url-name> --type <type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-across-network
      --type text              query parameter type: text; one of CITY, ISLAND, HOTEL, SPA, MEETING_ROOM, RESTAURANT, ATTRACTION, ACTIVITY, PLACE, COUNTRY (required)
```
