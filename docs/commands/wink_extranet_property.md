<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet property

Property operations

```text
wink extranet property [command]
```

Options:

```text
  -h, --help[=true|false]   help for property
```


## wink extranet property show-hotel-by-manager

Loads the full property record for the given managing-entity identifier, failing with 404 when no match exists

```text
wink extranet property show-hotel-by-manager [flags]
```

```text
Loads the full property record for the given managing-entity identifier, failing with 404 when no match exists.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property
```

Examples:

```text
  wink extranet property show-hotel-by-manager
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-hotel-by-manager
```


## wink extranet property suggest-amenities

Returns AI-suggested amenities as selectable key/value pairs for the property

```text
wink extranet property suggest-amenities [flags]
```

```text
Returns AI-suggested amenities as selectable key/value pairs for the property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/services/suggest
```

Examples:

```text
  wink extranet property suggest-amenities --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for suggest-amenities
      --language text          field language of the body: text (required)
```


## wink extranet property suggest-profile

Uses AI to generate suggested profile copy for the property based on the supplied request, returning the suggestions for review

```text
wink extranet property suggest-profile [flags]
```

```text
Uses AI to generate suggested profile copy for the property based on the supplied request, returning the suggestions for review.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/profile/suggest
```

Examples:

```text
  wink extranet property suggest-profile --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for suggest-profile
      --language text          field language of the body: text (required)
```


## wink extranet property update-profile

Applies changes to the property's core profile information (such as name and descriptive text) and returns the updated property

```text
wink extranet property update-profile [flags]
```

```text
Applies changes to the property's core profile information (such as name and descriptive text) and returns the updated property. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/profile
```

Examples:

```text
  wink extranet property update-profile --data @body.json
```

Options:

```text
      --architectural-style text   field architecturalStyle of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for update-profile
      --hotel-brand text           field hotelBrand of the body: text
      --hotel-category text        field hotelCategory of the body: text (required)
      --hotel-chain text           field hotelChain of the body: text
      --if-match string            only if the record still has this version: its version field, sent as the If-Match header
      --license-number text        field licenseNumber of the body: text
      --location-category text     field locationCategory of the body: text (required)
      --number-of-rooms number     field numberOfRooms of the body: a whole number (required)
      --segment-category text      field segmentCategory of the body: text (required)
      --stars number               field stars of the body: a whole number (required)
      --website text               field website of the body: text
      --when-built text            field whenBuilt of the body: text
```


## wink extranet property update-reservations-desk

Updates the reservation desk contact details and hours of operation for the property

```text
wink extranet property update-reservations-desk [flags]
```

```text
Updates the reservation desk contact details and hours of operation for the property. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/contact-info
```

Examples:

```text
  wink extranet property update-reservations-desk --data @body.json
```

Options:

```text
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
  -h, --help[=true|false]                  help for update-reservations-desk
      --if-match string                    only if the record still has this version: its version field, sent as the If-Match header
      --reservation-desk-end-time text     field reservationDeskEndTime of the body: text (required)
      --reservation-desk-start-time text   field reservationDeskStartTime of the body: text (required)
```


## wink extranet property update-services

Saves the property's amenity, accessibility, and security feature selections

```text
wink extranet property update-services [flags]
```

```text
Saves the property's amenity, accessibility, and security feature selections. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/services
```

Examples:

```text
  wink extranet property update-services --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-services
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
