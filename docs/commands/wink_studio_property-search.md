<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio property-search

Property search operations

```text
wink studio property-search [command]
```

Options:

```text
  -h, --help[=true|false]   help for property-search
```


## wink studio property-search list-searchable-categories

Returns the property category facets (category, location, segment, architecture, brand, chain) of the properties you can sell, with how many properties each covers

```text
wink studio property-search list-searchable-categories [flags]
```

```text
Returns the property category facets (category, location, segment, architecture, brand, chain) of the properties you can sell, with how many properties each covers.

GET /api/managing-entity/{managingEntityIdentifier}/studio/search/category/list
```

Examples:

```text
  wink studio property-search list-searchable-categories
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-categories
```


## wink studio property-search list-searchable-cities

Returns the distinct cities of the properties you can sell: value is the GeoNames id, label the city name, sorted by label

```text
wink studio property-search list-searchable-cities [flags]
```

```text
Returns the distinct cities of the properties you can sell: value is the GeoNames id, label the city name, sorted by label.

GET /api/managing-entity/{managingEntityIdentifier}/studio/search/city/list
```

Examples:

```text
  wink studio property-search list-searchable-cities
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-cities
```


## wink studio property-search list-searchable-continents

Returns the distinct continents of the properties you can sell, as value/label pairs sorted by label

```text
wink studio property-search list-searchable-continents [flags]
```

```text
Returns the distinct continents of the properties you can sell, as value/label pairs sorted by label.

GET /api/managing-entity/{managingEntityIdentifier}/studio/search/continent/list
```

Examples:

```text
  wink studio property-search list-searchable-continents
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-continents
```


## wink studio property-search list-searchable-countries

Returns the distinct countries of the properties you can sell: value is the GeoNames id, label the ISO country code, sorted by label

```text
wink studio property-search list-searchable-countries [flags]
```

```text
Returns the distinct countries of the properties you can sell: value is the GeoNames id, label the ISO country code, sorted by label.

GET /api/managing-entity/{managingEntityIdentifier}/studio/search/country/list
```

Examples:

```text
  wink studio property-search list-searchable-countries
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-searchable-countries
```


## wink studio property-search search-by-filters

Returns a page of properties matching the same filters a saved search stores (region, categories, amenities, stars, review rating, property name, or a point with a radius), each priced for the itinerary in the user session

```text
wink studio property-search search-by-filters [flags]
```

```text
Returns a page of properties matching the same filters a saved search stores (region, categories, amenities, stars, review rating, property name, or a point with a radius), each priced for the itinerary in the user session. Every matching property is in the page: one that cannot be priced for the itinerary has `available` false and no price. `criteria.showDirectOnly` limits results to properties you hold a direct sales channel with. Unless `criteria.showDirectOnly` is set, the first page also carries `supply` when aggregator hotels may be offered: those of a search for one city (or a map point, searched as its city) with dates, in their own list beside the paging of the properties, and what became of the source; the properties are returned either way. `supplySources` is ignored. Later pages carry no `supply`, so keep the one of page 0. A source marked `partial` may have more hotels than it lists.

POST /api/managing-entity/{managingEntityIdentifier}/studio/search/filtered
```

Examples:

```text
  wink studio property-search search-by-filters --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-by-filters
      --page number             field page of the body: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             field size of the body: a whole number
```


## wink studio property-search search-by-saved-list

Returns a page of properties matching a saved search (dynamic list) that belongs to this managing entity, each priced for the itinerary in the user session

```text
wink studio property-search search-by-saved-list <transactional-list> [flags]
```

```text
Returns a page of properties matching a saved search (dynamic list) that belongs to this managing entity, each priced for the itinerary in the user session. A list belonging to anyone else, or one that is not a saved search, is not found.

POST /api/managing-entity/{managingEntityIdentifier}/studio/search/list/{transactionalListIdentifier}
```

Examples:

```text
  wink studio property-search search-by-saved-list <transactional-list> --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-by-saved-list
      --page number             field page of the body: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             field size of the body: a whole number
```


## wink studio property-search search-latest

Returns the most recently added properties you can sell, newest first, each priced for the itinerary in the user session

```text
wink studio property-search search-latest [flags]
```

```text
Returns the most recently added properties you can sell, newest first, each priced for the itinerary in the user session.

POST /api/managing-entity/{managingEntityIdentifier}/studio/search/latest
```

Examples:

```text
  wink studio property-search search-latest --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for search-latest
      --page number            field page of the body: a whole number
      --size number            field size of the body: a whole number
```
