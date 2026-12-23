<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink property update

Change a part of the property

```text
wink property update [command]
```

Options:

```text
  -h, --help[=true|false]   help for update
```


## wink property update profile

Change the profile of the property

```text
wink property update profile [flags]
```

```text
Change the profile of the property.

A shortcut for "wink extranet property update-profile": the same request, and the same question before anything that is hard to undo.

Applies changes to the property's core profile information (such as name and descriptive text) and returns the updated property. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/profile
```

Examples:

```text
  wink property update profile --data @body.json
```

Options:

```text
      --architectural-style text   field architecturalStyle of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for profile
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


## wink property update reservations-desk

Change the contact details and hours of the reservations desk

```text
wink property update reservations-desk [flags]
```

```text
Change the contact details and hours of the reservations desk.

A shortcut for "wink extranet property update-reservations-desk": the same request, and the same question before anything that is hard to undo.

Updates the reservation desk contact details and hours of operation for the property. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/contact-info
```

Examples:

```text
  wink property update reservations-desk --data @body.json
```

Options:

```text
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
  -h, --help[=true|false]                  help for reservations-desk
      --if-match string                    only if the record still has this version: its version field, sent as the If-Match header
      --reservation-desk-end-time text     field reservationDeskEndTime of the body: text (required)
      --reservation-desk-start-time text   field reservationDeskStartTime of the body: text (required)
```


## wink property update services

Change the amenities, accessibility and security features of the property

```text
wink property update services [flags]
```

```text
Change the amenities, accessibility and security features of the property.

A shortcut for "wink extranet property update-services": the same request, and the same question before anything that is hard to undo.

Saves the property's amenity, accessibility, and security feature selections. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/services
```

Examples:

```text
  wink property update services --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for services
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
