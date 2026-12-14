<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet policy

Policy operations

```text
wink extranet policy [command]
```

Options:

```text
  -h, --help[=true|false]   help for policy
```


## wink extranet policy create

Persists the initial policy for the managing entity and returns the updated property; requires CONTENT:WRITE permission

```text
wink extranet policy create [flags]
```

```text
Persists the initial policy for the managing entity and returns the updated property; requires CONTENT:WRITE permission.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/policy/property
```

Examples:

```text
  wink extranet policy create --data @body.json
```

Options:

```text
      --check-in-time text                  field checkInTime of the body: text (required)
      --check-out-time text                 field checkOutTime of the body: text (required)
      --children-allowed[=true|false]       field childrenAllowed of the body: true or false (required)
      --children-minimum-age number         field childrenMinimumAge of the body: a whole number
      --data string                         the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                show the request that would be sent, and send nothing
  -h, --help[=true|false]                   help for create
      --infant-maximum-age number           field infantMaximumAge of the body: a whole number
      --internet-availability text          field internetAvailability of the body: text; one of YES, NO, YES_PAID (required)
      --internet-connection-location text   field internetConnectionLocation of the body: text; one of ENTIRE_PROPERTY, PUBLIC_AREAS, ALL_ROOMS, SOME_ROOMS, BUSINESS_CENTER
      --internet-connection-type text       field internetConnectionType of the body: text; one of WIFI, CABLE
      --parking-access text                 field parkingAccess of the body: text; one of PRIVATE, PUBLIC
      --parking-availability text           field parkingAvailability of the body: text; one of YES, NO, YES_PAID (required)
      --pet-max-weight-in-kilos number      field petMaxWeightInKilos of the body: a whole number
      --pets-allowed[=true|false]           field petsAllowed of the body: true or false (required)
```


## wink extranet policy show-property-policy

Returns the stored policy (e.g. children and pet rules) for the given managing entity, or a default policy when none has been set

```text
wink extranet policy show-property-policy [flags]
```

```text
Returns the stored policy (e.g. children and pet rules) for the given managing entity, or a default policy when none has been set.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/policy/property
```

Examples:

```text
  wink extranet policy show-property-policy
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-property-policy
```


## wink extranet policy update-property-policy

Replaces the existing policy for the managing entity with the supplied values and returns the updated property; requires CONTENT:WRITE permission

```text
wink extranet policy update-property-policy [flags]
```

```text
Replaces the existing policy for the managing entity with the supplied values and returns the updated property; requires CONTENT:WRITE permission. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/property/policy/property
```

Examples:

```text
  wink extranet policy update-property-policy --data @body.json
```

Options:

```text
      --check-in-time text                  field checkInTime of the body: text (required)
      --check-out-time text                 field checkOutTime of the body: text (required)
      --children-allowed[=true|false]       field childrenAllowed of the body: true or false (required)
      --children-minimum-age number         field childrenMinimumAge of the body: a whole number
      --data string                         the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                show the request that would be sent, and send nothing
  -h, --help[=true|false]                   help for update-property-policy
      --if-match string                     only if the record still has this version: its version field, sent as the If-Match header
      --infant-maximum-age number           field infantMaximumAge of the body: a whole number
      --internet-availability text          field internetAvailability of the body: text; one of YES, NO, YES_PAID (required)
      --internet-connection-location text   field internetConnectionLocation of the body: text; one of ENTIRE_PROPERTY, PUBLIC_AREAS, ALL_ROOMS, SOME_ROOMS, BUSINESS_CENTER
      --internet-connection-type text       field internetConnectionType of the body: text; one of WIFI, CABLE
      --parking-access text                 field parkingAccess of the body: text; one of PRIVATE, PUBLIC
      --parking-availability text           field parkingAvailability of the body: text; one of YES, NO, YES_PAID (required)
      --pet-max-weight-in-kilos number      field petMaxWeightInKilos of the body: a whole number
      --pets-allowed[=true|false]           field petsAllowed of the body: true or false (required)
```
