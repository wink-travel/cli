<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings managing-entity

Managing entity operations

```text
wink settings managing-entity [command]
```

Options:

```text
  -h, --help[=true|false]   help for managing-entity
```


## wink settings managing-entity change-name

Gives owners a way to change the name of their account

```text
wink settings managing-entity change-name [flags]
```

```text
Gives owners a way to change the name of their account. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/change-name
```

Examples:

```text
  wink settings managing-entity change-name --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for change-name
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --legal-name text        field legalName of the body: text
      --trade-name text        field tradeName of the body: text (required)
```


## wink settings managing-entity fix-city

Add city record profile

```text
wink settings managing-entity fix-city [flags]
```

```text
Add city record profile.

PATCH /api/managing-entity/{managingEntityIdentifier}/fix/city
```

Examples:

```text
  wink settings managing-entity fix-city --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --geo-name-id text       field geoNameId of the body: text (required)
  -h, --help[=true|false]      help for fix-city
```


## wink settings managing-entity is-name-unique

Verifies that the name is unique

```text
wink settings managing-entity is-name-unique [flags]
```

```text
Verifies that the name is unique.

GET /api/managing-entity/name
```

Examples:

```text
  wink settings managing-entity is-name-unique --name <name>
```

Options:

```text
      --dry-run[=true|false]              show the request that would be sent, and send nothing
      --geo-name-id text                  query parameter geoNameId: text
  -h, --help[=true|false]                 help for is-name-unique
      --managing-entity-identifier text   query parameter managingEntityIdentifier: text
      --name text                         query parameter name: text (required)
```


## wink settings managing-entity is-unique-id-unique

Check whether a human-friendly unique ID is available (unique) for a managing entity

```text
wink settings managing-entity is-unique-id-unique [flags]
```

```text
Check whether a human-friendly unique ID is available (unique) for a managing entity. Pass an identifier to exclude the current owner of that ID.

POST /api/managing-entity-unique-id-check
```

Examples:

```text
  wink settings managing-entity is-unique-id-unique --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for is-unique-id-unique
      --identifier text        field identifier of the body: text
      --name text              field name of the body: text (required)
```


## wink settings managing-entity is-url-name-unique

Check whether a URL slug (url-name) is available before assigning it to a managing entity

```text
wink settings managing-entity is-url-name-unique [flags]
```

```text
Check whether a URL slug (url-name) is available before assigning it to a managing entity. Pass an identifier to exclude the entity that already owns the slug.

POST /api/managing-entity-url-name-check
```

Examples:

```text
  wink settings managing-entity is-url-name-unique --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for is-url-name-unique
      --identifier text        field identifier of the body: text
      --name text              field name of the body: text (required)
```


## wink settings managing-entity list

List every managing entity the authenticated user is associated with, across all roles (owner, manager, etc.), unfiltered

```text
wink settings managing-entity list [flags]
```

```text
List every managing entity the authenticated user is associated with, across all roles (owner, manager, etc.), unfiltered.

GET /api/managing-entity/list/all
```

Examples:

```text
  wink settings managing-entity list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink settings managing-entity list-accessible

List every managing entity you own, optionally narrowed to a single entity type via the \`type\` query parameter

```text
wink settings managing-entity list-accessible [flags]
```

```text
List every managing entity you own, optionally narrowed to a single entity type via the `type` query parameter.

GET /api/managing-entity/list
```

Examples:

```text
  wink settings managing-entity list-accessible
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-accessible
      --type text              query parameter type: text; one of TRIP_PAY, FACILITATOR, DIRECT, APPLICATION, HOTEL, TRAVELIKO, CORPORATE, TRAVEL_AGENT, INFLUENCER, BLOGGER, DESTINATION, CHANNEL_MANAGER, PROPERTY_MANAGEMENT_SYSTEM, CENTRAL_RESERVATION_SYSTEM, GOOGLE_HOTEL_API, MANAGEMENT_COMPANY, CHAIN, BRAND, EVENT_ORGANIZER, OTHER
```


## wink settings managing-entity register

Registers a new managing entity (property group, affiliate account, or payment facilitator) for the authenticated user, capturing complete onboarding details

```text
wink settings managing-entity register [flags]
```

```text
Registers a new managing entity (property group, affiliate account, or payment facilitator) for the authenticated user, capturing complete onboarding details. The caller's IP address is recorded for audit purposes.

POST /api/managing-entity
```

Examples:

```text
  wink settings managing-entity register --data @body.json
```

Options:

```text
      --account-email text                     field accountEmail of the body: text (required)
      --account-phone-number text              field accountPhoneNumber of the body: text (required)
      --city-geo-name-id text                  field cityGeoNameId of the body: text (required)
      --currency-code text                     field currencyCode of the body: text (required)
      --data string                            the JSON request body: @file, - for standard input, or the JSON itself
      --description text                       field description of the body: text (required)
      --dry-run[=true|false]                   show the request that would be sent, and send nothing
  -h, --help[=true|false]                      help for register
      --legal-name text                        field legalName of the body: text
      --marketing-optin-allowed[=true|false]   field marketingOptinAllowed of the body: true or false
      --name text                              field name of the body: text (required)
      --owner-type text                        field ownerType of the body: text; one of COMPANY, INDIVIDUAL (required)
      --place-id text                          field placeId of the body: text (required)
      --type text                              field type of the body: text; one of APPLICATION, HOTEL, CORPORATE, TRAVEL_AGENT, INFLUENCER, BLOGGER, DESTINATION, CHANNEL_MANAGER, PROPERTY_MANAGEMENT_SYSTEM, CENTRAL_RESERVATION_SYSTEM, MANAGEMENT_COMPANY, CHAIN, BRAND, EVENT_ORGANIZER, OTHER (required)
      --url text                               field url of the body: text
      --url-name text                          field urlName of the body: text (required)
```


## wink settings managing-entity register-from-wink-links

Registers a new managing entity from the minimal WinkLinks onboarding payload, which requires only the information collected during the Wink Links invitation flow

```text
wink settings managing-entity register-from-wink-links [flags]
```

```text
Registers a new managing entity from the minimal WinkLinks onboarding payload, which requires only the information collected during the Wink Links invitation flow. Use this endpoint for simplified, accelerated onboarding. The caller's IP address is recorded for audit purposes.

POST /api/managing-entity/winklinks
```

Examples:

```text
  wink settings managing-entity register-from-wink-links --data @body.json
```

Options:

```text
      --city-geo-name-id text   field cityGeoNameId of the body: text (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --description text        field description of the body: text (required)
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for register-from-wink-links
      --name text               field name of the body: text (required)
      --owner-type text         field ownerType of the body: text; one of COMPANY, INDIVIDUAL (required)
      --type text               field type of the body: text; one of TRIP_PAY, FACILITATOR, DIRECT, APPLICATION, HOTEL, TRAVELIKO, CORPORATE, TRAVEL_AGENT, INFLUENCER, BLOGGER, DESTINATION, CHANNEL_MANAGER, PROPERTY_MANAGEMENT_SYSTEM, CENTRAL_RESERVATION_SYSTEM, GOOGLE_HOTEL_API, MANAGEMENT_COMPANY, CHAIN, BRAND, EVENT_ORGANIZER, OTHER (required)
      --url-name text           field urlName of the body: text
```


## wink settings managing-entity remove

Delete a managing entity by identifier

```text
wink settings managing-entity remove <account-id> [flags]
```

```text
Delete a managing entity by identifier. An account that is under review, suspended or rejected can only be deleted by a platform administrator.

DELETE /api/managing-entity/{managingEntityIdentifier}
```

Examples:

```text
  wink settings managing-entity remove <account-id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink settings managing-entity search

Paginated, filterable search across the managing entities you can access (admins see all)

```text
wink settings managing-entity search [flags]
```

```text
Paginated, filterable search across the managing entities you can access (admins see all). Filter by lifecycle state in the request body. Use this to power a 'select an account to manage' grid.

POST /api/managing-entity/grid
```

Examples:

```text
  wink settings managing-entity search --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
```


## wink settings managing-entity show

Retrieve a single managing entity by its identifier

```text
wink settings managing-entity show [flags]
```

```text
Retrieve a single managing entity by its identifier. Requires read access to that entity.

GET /api/managing-entity/{managingEntityIdentifier}
```

Examples:

```text
  wink settings managing-entity show
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink settings managing-entity update-account-representative

Updates managing entity account representative

```text
wink settings managing-entity update-account-representative [flags]
```

```text
Updates managing entity account representative. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/account-representative
```

Examples:

```text
  wink settings managing-entity update-account-representative --data @body.json
```

Options:

```text
      --account-email text          field accountEmail of the body: text (required)
      --account-phone-number text   field accountPhoneNumber of the body: text (required)
      --data string                 the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]        show the request that would be sent, and send nothing
  -h, --help[=true|false]           help for update-account-representative
      --if-match string             only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings managing-entity update-address

Updates managing entity address

```text
wink settings managing-entity update-address [flags]
```

```text
Updates managing entity address. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/address
```

Examples:

```text
  wink settings managing-entity update-address --data @body.json
```

Options:

```text
      --address1 text          field address1 of the body: text
      --address2 text          field address2 of the body: text
      --city text              field city of the body: text
      --country text           field country of the body: text
      --country-code text      field countryCode of the body: text
      --county text            field county of the body: text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --full-address text      field fullAddress of the body: text
  -h, --help[=true|false]      help for update-address
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --postal-code text       field postalCode of the body: text
      --state text             field state of the body: text
```


## wink settings managing-entity update-company-online-presence

Updates affiliate account online presence

```text
wink settings managing-entity update-company-online-presence [flags]
```

```text
Updates affiliate account online presence. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/online-presence
```

Examples:

```text
  wink settings managing-entity update-company-online-presence --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-company-online-presence
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings managing-entity update-owner

Updates entity owner

```text
wink settings managing-entity update-owner [flags]
```

```text
Updates entity owner. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/owner
```

Examples:

```text
  wink settings managing-entity update-owner --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-owner
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --user-identifier text   field userIdentifier of the body: text (required)
```


## wink settings managing-entity update-profile

Update the managing entity's display name and description

```text
wink settings managing-entity update-profile [flags]
```

```text
Update the managing entity's display name and description. Returns the updated entity once the change is applied. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/profile
```

Examples:

```text
  wink settings managing-entity update-profile --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --description text       field description of the body: text (required)
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-profile
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --legal-name text        field legalName of the body: text
      --name text              field name of the body: text (required)
```


## wink settings managing-entity update-status

Update the managing entity's lifecycle status and return the updated entity

```text
wink settings managing-entity update-status [flags]
```

```text
Update the managing entity's lifecycle status and return the updated entity. Requires full account access. Without platform administrator rights you can only switch between ACTIVE and INACTIVE, or set REMOVED on an account that is ACTIVE, INACTIVE or PENDING_APPROVAL; every other change is refused with 403.

PATCH /api/managing-entity/{managingEntityIdentifier}/status
```

Examples:

```text
  wink settings managing-entity update-status --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-status
      --reason text            field reason of the body: text
      --status text            field status of the body: text; one of PENDING_APPROVAL, ACTIVE, INACTIVE, UNDER_REVIEW, SUSPENDED, REJECTED, REMOVED (required)
```


## wink settings managing-entity update-unique-id

Updates managing entity unique ID

```text
wink settings managing-entity update-unique-id [flags]
```

```text
Updates managing entity unique ID. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/unique-id
```

Examples:

```text
  wink settings managing-entity update-unique-id --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-unique-id
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --unique-id text         field uniqueId of the body: text (required)
```


## wink settings managing-entity update-url-name

Updates managing entity url slug

```text
wink settings managing-entity update-url-name [flags]
```

```text
Updates managing entity url slug. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/url-name
```

Examples:

```text
  wink settings managing-entity update-url-name --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-url-name
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --url-name text          field urlName of the body: text (required)
```


## wink settings managing-entity verify-name

Check whether a managing-entity display name is available (unique)

```text
wink settings managing-entity verify-name [flags]
```

```text
Check whether a managing-entity display name is available (unique). Optionally exclude an existing entity by identifier so it can keep its own name.

POST /api/managing-entity-name-check
```

Examples:

```text
  wink settings managing-entity verify-name --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for verify-name
      --identifier text        field identifier of the body: text
      --name text              field name of the body: text (required)
```
