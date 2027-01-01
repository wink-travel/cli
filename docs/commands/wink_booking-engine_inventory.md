<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine inventory

Inventory operations

```text
wink booking-engine inventory [command]
```

Options:

```text
  -h, --help[=true|false]   help for inventory
```


## wink booking-engine inventory list-property-reviews

Return one page of a property's approved guest reviews, newest first, in the same shape as the Partner API's Content.ListReviews (camelCase)

```text
wink booking-engine inventory list-property-reviews [flags]
```

```text
Return one page of a property's approved guest reviews, newest first, in the same shape as the Partner API's Content.ListReviews (camelCase). Identify the property with urlName or hotelIdentifier (exactly one of the two; giving neither or both is a 400). A property is served only when it is available and the managing entity in the path has an active sales channel for it; otherwise the answer is a 404, identical to an unknown property. Only reviews the property approved are returned, and a review carries entityId and urls only when its image was approved too. page is zero-based (default 0, at most 10000); size is 1 to 100 (default 25); anything else is a 400. A page past the last one is a 200 with no reviews and the true totals. The response carries cacheToken, and an ETag equal to the quoted cacheToken with Cache-Control: no-cache; send the ETag back in If-None-Match to receive 304 Not Modified while the page is unchanged.

GET /api/public/{managingEntityIdentifier}/inventory/reviews
```

Examples:

```text
  wink booking-engine inventory list-property-reviews
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for list-property-reviews
      --hotel-identifier text           query parameter hotelIdentifier: text
      --page number                     query parameter page: a whole number
      --size number                     query parameter size: a whole number
      --url-name text                   query parameter urlName: text
```


## wink booking-engine inventory record-visit

Record one visit to a property's booking page

```text
wink booking-engine inventory record-visit [flags]
```

```text
Record one visit to a property's booking page. Call it once per landing view, not on every change of dates or currency: every call is recorded. Identify the property with propertyId or urlName (exactly one of the two; giving neither or both is a 400). A property is recorded only when it is available and the managing entity in the path has an active sales channel for it; otherwise the answer is a 404, identical to an unknown property. customizationIdentifier, when given, must be a customization of that managing entity, else the answer is a 404. How the guest arrived is read from the X-Wink-Source and X-Wink-Link request headers; an unverifiable claim is recorded as DIRECT. Recording is best effort and never changes the answer: a 204 means the request was valid, not that the visit was stored.

POST /api/public/{managingEntityIdentifier}/inventory/visit
```

Examples:

```text
  wink booking-engine inventory record-visit --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for record-visit
      --property-id text                field propertyId of the body: text
      --url-name text                   field urlName of the body: text
```


## wink booking-engine inventory search-grid-by-city

Returns a page of available properties located in or around the requested city, as grid items

```text
wink booking-engine inventory search-grid-by-city [flags]
```

```text
Returns a page of available properties located in or around the requested city, as grid items. Replaces the deprecated `POST search/city`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/city
```

Examples:

```text
  wink booking-engine inventory search-grid-by-city --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --geo-name-id text                field geoNameId of the body: text
  -h, --help[=true|false]               help for search-grid-by-city
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --url-name text                   field urlName of the body: text
```


## wink booking-engine inventory search-grid-by-filters

Returns a page of properties matching the same filters a saved search stores (region, categories, amenities, stars, review rating, property name, or a point with a radius), as grid items, without saving a list first

```text
wink booking-engine inventory search-grid-by-filters [flags]
```

```text
Returns a page of properties matching the same filters a saved search stores (region, categories, amenities, stars, review rating, property name, or a point with a radius), as grid items, without saving a list first. `filters.showDirectOnly` limits results to properties you hold a direct sales channel with. Replaces the deprecated `POST search/filtered`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/filtered
```

Examples:

```text
  wink booking-engine inventory search-grid-by-filters --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-grid-by-filters
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory search-grid-by-geo-location

Returns a page of properties near a point or within map bounds, as grid items; populate either \`request.userSession.location\` or \`request.userSession.bounds\`

```text
wink booking-engine inventory search-grid-by-geo-location [flags]
```

```text
Returns a page of properties near a point or within map bounds, as grid items; populate either `request.userSession.location` or `request.userSession.bounds`. A point search is ordered nearest first and each card carries `distanceInMeters`. Only hotel cards exist in the grid, so `inventoryTypes` is not used, exactly as in the deprecated search. Replaces the deprecated `POST search/geo`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/geo
```

Examples:

```text
  wink booking-engine inventory search-grid-by-geo-location --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-grid-by-geo-location
      --page number                     field page of the body: a whole number
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number
```


## wink booking-engine inventory search-grid-by-saved-list

Returns a page of properties matching a saved search (dynamic list) that belongs to this managing entity, as grid items, with the list itself

```text
wink booking-engine inventory search-grid-by-saved-list <dynamic-list> [flags]
```

```text
Returns a page of properties matching a saved search (dynamic list) that belongs to this managing entity, as grid items, with the list itself. A list belonging to anyone else is not found. Replaces the deprecated `POST search/list/{dynamicListIdentifier}`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/list/{dynamicListIdentifier}
```

Examples:

```text
  wink booking-engine inventory search-grid-by-saved-list <dynamic-list> --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-grid-by-saved-list
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory search-grid-latest

Returns the most recently added properties you can sell, newest first, as a page of grid items; the deprecated search answers a bare array

```text
wink booking-engine inventory search-grid-latest [flags]
```

```text
Returns the most recently added properties you can sell, newest first, as a page of grid items; the deprecated search answers a bare array. The total is not known: `totalElements` is a lower bound and `last` stays false while a full page comes back. Replaces the deprecated `POST search/latest`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/latest
```

Examples:

```text
  wink booking-engine inventory search-grid-latest --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-grid-latest
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory search-ranked-by-agency

Returns a page of properties represented by a given management agency, ordered by the requested scoring type, as grid items; cards carry no indicative price band, as with the deprecated endpoint

```text
wink booking-engine inventory search-ranked-by-agency [flags]
```

```text
Returns a page of properties represented by a given management agency, ordered by the requested scoring type, as grid items; cards carry no indicative price band, as with the deprecated endpoint. Replaces the deprecated `POST ranked/search/agency`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/ranked/agency
```

Examples:

```text
  wink booking-engine inventory search-ranked-by-agency --data @body.json
```

Options:

```text
      --city-geo-name-id text           field cityGeoNameId of the body: text
      --city-url-name text              field cityUrlName of the body: text
      --country-code text               field countryCode of the body: text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-ranked-by-agency
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine inventory search-ranked-by-city

Returns a page of properties in or around a city, ordered by the requested scoring type, as grid items

```text
wink booking-engine inventory search-ranked-by-city [flags]
```

```text
Returns a page of properties in or around a city, ordered by the requested scoring type, as grid items. Replaces the deprecated `POST ranked/search/city`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/ranked/city
```

Examples:

```text
  wink booking-engine inventory search-ranked-by-city --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --geo-name-id text                field geoNameId of the body: text
  -h, --help[=true|false]               help for search-ranked-by-city
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
      --url-name text                   field urlName of the body: text
```


## wink booking-engine inventory search-ranked-by-country

Returns a page of properties within a country, ordered by the requested scoring type, as grid items

```text
wink booking-engine inventory search-ranked-by-country [flags]
```

```text
Returns a page of properties within a country, ordered by the requested scoring type, as grid items. Replaces the deprecated `POST ranked/search/country`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/ranked/country
```

Examples:

```text
  wink booking-engine inventory search-ranked-by-country --data @body.json
```

Options:

```text
      --country-code text               field countryCode of the body: text (required)
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-ranked-by-country
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine inventory search-ranked-global

Returns a page of the best-scoring properties worldwide, ordered by the requested scoring type, as grid items; useful as a default result set before any search terms are entered

```text
wink booking-engine inventory search-ranked-global [flags]
```

```text
Returns a page of the best-scoring properties worldwide, ordered by the requested scoring type, as grid items; useful as a default result set before any search terms are entered. Replaces the deprecated `POST ranked/search/global`; the request is the same, the answer is a grid response with prices in the property's currency and FX quotes.

POST /api/public/{managingEntityIdentifier}/inventory/search/ranked/global
```

Examples:

```text
  wink booking-engine inventory search-ranked-global --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-ranked-global
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW (required)
```


## wink booking-engine inventory search-seller-inventory

Returns a paginated page of sellable inventory items resolved from a statically defined list

```text
wink booking-engine inventory search-seller-inventory [flags]
```

```text
Returns a paginated page of sellable inventory items resolved from a statically defined list.

POST /api/public/{managingEntityIdentifier}/inventory/grid
```

Examples:

```text
  wink booking-engine inventory search-seller-inventory --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-seller-inventory
      --identifier text                 field identifier of the body: text (required)
      --locale text                     field locale of the body: text
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory search-seller-inventory-ranked-list

Returns a paginated page of sellable inventory items ordered by their computed ranking

```text
wink booking-engine inventory search-seller-inventory-ranked-list [flags]
```

```text
Returns a paginated page of sellable inventory items ordered by their computed ranking.

POST /api/public/{managingEntityIdentifier}/inventory/ranked/grid
```

Examples:

```text
  wink booking-engine inventory search-seller-inventory-ranked-list --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-seller-inventory-ranked-list
      --identifier text                 field identifier of the body: text (required)
      --locale text                     field locale of the body: text
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory search-transactional-list-items

Returns a paginated page of sellable inventory items resolved from a transactional list (curated, saved search, or ranked destination)

```text
wink booking-engine inventory search-transactional-list-items <transactional-list> [flags]
```

```text
Returns a paginated page of sellable inventory items resolved from a transactional list (curated, saved search, or ranked destination).

POST /api/public/{managingEntityIdentifier}/inventory/list/{transactionalListIdentifier}
```

Examples:

```text
  wink booking-engine inventory search-transactional-list-items <transactional-list> --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for search-transactional-list-items
      --identifier text                 field identifier of the body: text (required)
      --locale text                     field locale of the body: text
      --page number                     field page of the body: a whole number (required)
      --paginate[=true|false]           fetch every page of the list and merge them into one
      --size number                     field size of the body: a whole number (required)
```


## wink booking-engine inventory show-aggregator-hotel

Returns an aggregator hotel's content and live rates as the affiliate sells it: what the card of a link to it returns, without a link

```text
wink booking-engine inventory show-aggregator-hotel <supplier> [flags]
```

```text
Returns an aggregator hotel's content and live rates as the affiliate sells it: what the card of a link to it returns, without a link. Rates are priced only when the request body sets applyCallerLocation to true, because the guest's country decides which rates may be shown; otherwise, and when the source has no rates, the inventory is unpriced. The answer is a 404 for an unknown hotel, an unknown affiliate, or a hotel the platform does not offer, and a 503 when the source is not available. The response carries Cache-Control: no-store.

POST /api/public/{managingEntityIdentifier}/inventory/aggregator/{supplierIdentifier}
```

Examples:

```text
  wink booking-engine inventory show-aggregator-hotel <supplier> --data @body.json
```

Options:

```text
      --apply-caller-location[=true|false]   field applyCallerLocation of the body: true or false
      --data string                          the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                 show the request that would be sent, and send nothing
  -h, --help[=true|false]                    help for show-aggregator-hotel
      --image-format text                    field imageFormat of the body: text
      --include text                         query parameter include: text, may be repeated
      --language text                        query parameter language: text
```


## wink booking-engine inventory show-card

Resolves a transactional URL by id or short code

```text
wink booking-engine inventory show-card <id-or-code> [flags]
```

```text
Resolves a transactional URL by id or short code. The response is the link's configuration, the property's static content exactly as /inventory/content returns it (shaped by the include, maxMedia and language query parameters, which select content scopes) and the property's priced inventory exactly as /inventory/property returns it (shaped by the request body, including its own include of inventory sections), for the link's hotel as its owner sells it. Every room is priced. roomType and ratePlan override the stored focus and name the room and rate plan in effect (effectiveRoomTypeIdentifier and effectiveRatePlanIdentifier); unknown or inactive values are ignored. effectiveRatePlanIdentifier is null when the named rate plan is not on sale for the dates while the room sells under another plan. The answer is a 404 for an unknown link or a hotel the owner cannot sell. If the hotel cannot be priced (typically because its currency has no usable platform exchange rate) the card is still returned with its content and an inventory with no rooms and no exchange quotes: available is false, commission is 0 and lastUpdate and heroImageUrl are null, because none of them is meaningful without prices. The request body's include (the inventory sections to price: ADD_ON, RESTAURANT, MEETING_ROOM, SPA, ATTRACTION, ACTIVITY, PLACE, ANNOUNCEMENT) and the include query parameter (the content scopes: PROPERTY_DETAILS, ROOM_TYPE and the others listed there) are two different lists that share a name. For a link to an aggregator hotel (source AGGREGATOR) the card also carries source and capabilities, its content is limited to what the source gives (name, stars, place, address and descriptions), its rooms are the source's live rates, priced only when the request body sets applyCallerLocation to true (the guest's country decides which rates may be shown) and the stay is eligible, and roomType and ratePlan do not apply; otherwise the inventory is unpriced. The response carries Cache-Control: no-store.

POST /api/public/transactional-url/{idOrCode}
```

Examples:

```text
  wink booking-engine inventory show-card <id-or-code> --data @body.json
```

Options:

```text
      --apply-caller-location[=true|false]   field applyCallerLocation of the body: true or false
      --data string                          the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                 show the request that would be sent, and send nothing
  -h, --help[=true|false]                    help for show-card
      --image-format text                    field imageFormat of the body: text
      --include text                         query parameter include: text, may be repeated
      --language text                        query parameter language: text
      --max-media number                     query parameter maxMedia: a whole number
      --rate-plan text                       query parameter ratePlan: text
      --room-type text                       query parameter roomType: text
```


## wink booking-engine inventory show-consumable-url

Resolves a 5-character share code into its bookable inventory, merging the posted user session and the caller's geo-IP location, and records a view

```text
wink booking-engine inventory show-consumable-url <code> [flags]
```

```text
Resolves a 5-character share code into its bookable inventory, merging the posted user session and the caller's geo-IP location, and records a view.

POST /api/public/shareable-link/{code}
```

Examples:

```text
  wink booking-engine inventory show-consumable-url <code> --data @body.json
```

Options:

```text
      --cid text                                   query parameter cid: text
      --currency text                              field currency of the body: text
      --data string                                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                       show the request that would be sent, and send nothing
      --gl text                                    query parameter _gl: text
  -h, --help[=true|false]                          help for show-consumable-url
      --language text                              field language of the body: text
      --lifestyle text                             field lifestyle of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --r text                                     query parameter r: text
      --residency text                             field residency of the body: text
      --rp text                                    query parameter rp: text
      --rt text                                    query parameter rt: text
      --selected-room-configuration-index number   field selectedRoomConfigurationIndex of the body: a whole number
```


## wink booking-engine inventory show-grid-item

Returns a single hotel grid item, addressed by its item reference

```text
wink booking-engine inventory show-grid-item [flags]
```

```text
Returns a single hotel grid item, addressed by its item reference. A guest room reference returns the hotel card with a room focus. Add-ons and venue types are not grid content and are rejected with 400.

POST /api/public/{managingEntityIdentifier}/inventory/grid/item
```

Examples:

```text
  wink booking-engine inventory show-grid-item --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for show-grid-item
      --locale text                     field locale of the body: text
```


## wink booking-engine inventory show-property-content

Return one property's static content without availability or rates, in the same shape as the Partner API's Content.GetProperty (camelCase)

```text
wink booking-engine inventory show-property-content [flags]
```

```text
Return one property's static content without availability or rates, in the same shape as the Partner API's Content.GetProperty (camelCase). Identify the property with urlName or hotelIdentifier (exactly one of the two; giving neither or both is a 400). A property is served only when it is available and the managing entity in the path has an active sales channel for it; otherwise the answer is a 404, identical to an unknown property. By default only the basics (identity, location and media) are returned: ask for more with include, a comma-separated list or repeated parameter of PROPERTY_DETAILS, RESTAURANT, SPA, MEETING_ROOM, ACTIVITY, ATTRACTION, PLACE, CANCELLATION_POLICY, PERK, ROOM_TYPE and RATE_PLAN (case-insensitive; an unknown name is a 400). includedScopes in the response states which collections were populated. maxMedia caps the images and, separately, the videos of every entity (0 = no cap). The response carries contentVersion and cacheToken, and an ETag equal to the quoted cacheToken with Cache-Control: no-cache; send the ETag back in If-None-Match to receive 304 Not Modified while the content is unchanged.

GET /api/public/{managingEntityIdentifier}/inventory/content
```

Examples:

```text
  wink booking-engine inventory show-property-content
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for show-property-content
      --hotel-identifier text           query parameter hotelIdentifier: text
      --include text                    query parameter include: text, may be repeated
      --language text                   query parameter language: text
      --max-media number                query parameter maxMedia: a whole number
      --url-name text                   query parameter urlName: text
```


## wink booking-engine inventory show-property-inventory

(deprecated) Return one property's content, availability and rates for the requested dates, pruned to the caller's language and image/video limits

```text
wink booking-engine inventory show-property-inventory [flags]
```

```text
Deprecated by the platform.

Return one property's content, availability and rates for the requested dates, pruned to the caller's language and image/video limits.

POST /api/public/{managingEntityIdentifier}/inventory
```

Examples:

```text
  wink booking-engine inventory show-property-inventory --data @body.json
```

Options:

```text
      --customization-identifier text                    query parameter customizationIdentifier: text
      --data string                                      the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                             show the request that would be sent, and send nothing
  -h, --help[=true|false]                                help for show-property-inventory
      --hotel-identifier text                            field hotelIdentifier of the body: text
      --images number                                    query parameter images: a whole number
      --show-activities[=true|false]                     field showActivities of the body: true or false
      --show-add-on-offers[=true|false]                  field showAddOnOffers of the body: true or false
      --show-aggregate-green-index-scores[=true|false]   field showAggregateGreenIndexScores of the body: true or false
      --show-announcements[=true|false]                  field showAnnouncements of the body: true or false
      --show-attractions[=true|false]                    field showAttractions of the body: true or false
      --show-hotel[=true|false]                          field showHotel of the body: true or false
      --show-images[=true|false]                         field showImages of the body: true or false
      --show-meeting-rooms[=true|false]                  field showMeetingRooms of the body: true or false
      --show-metadata[=true|false]                       field showMetadata of the body: true or false
      --show-places[=true|false]                         field showPlaces of the body: true or false
      --show-recognition[=true|false]                    field showRecognition of the body: true or false
      --show-restaurants[=true|false]                    field showRestaurants of the body: true or false
      --show-reviews[=true|false]                        field showReviews of the body: true or false
      --show-room-types[=true|false]                     field showRoomTypes of the body: true or false
      --show-spas[=true|false]                           field showSpas of the body: true or false
      --show-videos[=true|false]                         field showVideos of the body: true or false
      --url-name text                                    field urlName of the body: text
      --videos number                                    query parameter videos: a whole number
```


## wink booking-engine inventory show-property-list

(deprecated) Resolve content, availability and rates for several properties in parallel and return them as a single batched response

```text
wink booking-engine inventory show-property-list [flags]
```

```text
Deprecated by the platform.

Resolve content, availability and rates for several properties in parallel and return them as a single batched response.

POST /api/public/{managingEntityIdentifier}/inventory/list
```

Examples:

```text
  wink booking-engine inventory show-property-list --data @body.json
```

Options:

```text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for show-property-list
      --images number                   query parameter images: a whole number
      --videos number                   query parameter videos: a whole number
```


## wink booking-engine inventory show-property-offers

Return one property's priced room offers for a stay, with the same fields as the Partner API's Inventory.GetPropertyInventory, using REST-style (camelCase) names and enum values

```text
wink booking-engine inventory show-property-offers [flags]
```

```text
Return one property's priced room offers for a stay, with the same fields as the Partner API's Inventory.GetPropertyInventory, using REST-style (camelCase) names and enum values. Identify the property with propertyId or urlName (exactly one of the two; giving neither or both is a 400). A property is served only when it is available and the managing entity in the path has an active sales channel for it; otherwise the answer is a 404, identical to an unknown property. Amounts are int64 minor units of the property's own currency, declared on the property as currency.currencyCode (currencyExponent decimal places) with currency.fxQuotes giving the exchange rates out of it: USD always, plus each of userSession.quoteCurrencies. The exception, and the preferred path for showing a price in a quoted currency, is each rate's convertedAmounts: its room amounts converted the way the cart converts them, as decimal strings with exactly two decimals, display only, at most one per currency.fxQuotes entry. Find an entry by currencyCode, never by position; it is empty when the rate is unavailable or unpriced or its stay has no nightly breakdown. For a currency with no entry, fall back: multiply a total by a rate and round once at the target currency's exponent, converting a rate plan's fees entry by entry as unitExtraChargeAmounts describes. Rates are for display and never bind a charge. When nothing is available, roomTypes is empty and the currency is still declared. include adds ADD_ON, RESTAURANT, MEETING_ROOM, SPA, ATTRACTION, ACTIVITY, PLACE and ANNOUNCEMENT sections; unknown values are ignored. The stay is limited to 90 nights, 10 rooms, 20 guests per room and a check-in within 730 days. Rates list perkIds only: resolve them via inventory/content?include=PERK. Never cached: Cache-Control is no-store.

POST /api/public/{managingEntityIdentifier}/inventory/property
```

Examples:

```text
  wink booking-engine inventory show-property-offers --data @body.json
```

Options:

```text
      --apply-caller-location[=true|false]   field applyCallerLocation of the body: true or false
      --data string                          the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                 show the request that would be sent, and send nothing
  -h, --help[=true|false]                    help for show-property-offers
      --image-format text                    field imageFormat of the body: text
      --property-id text                     field propertyId of the body: text
      --url-name text                        field urlName of the body: text
```


## wink booking-engine inventory show-property-rate-period

(deprecated) Return the best available rate for every check-in/check-out date-range combination for a property

```text
wink booking-engine inventory show-property-rate-period [flags]
```

```text
Deprecated by the platform.

Return the best available rate for every check-in/check-out date-range combination for a property.

POST /api/public/{managingEntityIdentifier}/inventory/period
```

Examples:

```text
  wink booking-engine inventory show-property-rate-period --data @body.json
```

Options:

```text
      --adults number                   field adults of the body: a whole number
      --currency text                   field currency of the body: text
      --customization-identifier text   query parameter customizationIdentifier: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for show-property-rate-period
      --hotel-identifier text           field hotelIdentifier of the body: text (required)
      --language text                   field language of the body: text (required)
      --period-in-days number           field periodInDays of the body: a whole number
      --start-date date                 field startDate of the body: a date, YYYY-MM-DD (required)
```


## wink booking-engine inventory show-transactional-url-map

Load the standard map of a shareable link (TransactionalUrl): one pin at the link's hotel, at its lowest price for a night a month ahead for two, in the link customization's currency

```text
wink booking-engine inventory show-transactional-url-map <id-or-code> [flags]
```

```text
Load the standard map of a shareable link (TransactionalUrl): one pin at the link's hotel, at its lowest price for a night a month ahead for two, in the link customization's currency. The map is not configurable; it is centred on the hotel. Clicking the pin is meant to open the hotel card. Accepts the link's id or its short code; the map is identified by the link id either way.

GET /api/public/transactional-url/{idOrCode}/map
```

Examples:

```text
  wink booking-engine inventory show-transactional-url-map <id-or-code>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-transactional-url-map
```
