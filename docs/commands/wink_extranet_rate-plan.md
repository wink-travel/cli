<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet rate-plan

Rate plan operations

```text
wink extranet rate-plan [command]
```

Options:

```text
  -h, --help[=true|false]   help for rate-plan
```


## wink extranet rate-plan create

Create and persist a new rate plan for the given property with all availability restrictions, meal inclusions, length-of-stay requirements, occupancy limits, and pricing modifiers

```text
wink extranet rate-plan create [flags]
```

```text
Create and persist a new rate plan for the given property with all availability restrictions, meal inclusions, length-of-stay requirements, occupancy limits, and pricing modifiers. Returns HTTP 201 with the created rate plan. Requires INVENTORY:WRITE on the managing entity.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/rate-plan
```

Examples:

```text
  wink extranet rate-plan create --data @body.json
```

Options:

```text
      --all-inclusive[=true|false]                field allInclusive of the body: true or false (required)
      --all-inclusive-plus-alcohol[=true|false]   field allInclusivePlusAlcohol of the body: true or false (required)
      --breakfast[=true|false]                    field breakfast of the body: true or false (required)
      --brunch[=true|false]                       field brunch of the body: true or false (required)
      --cancellation-policy-identifier text       field cancellationPolicyIdentifier of the body: text (required)
      --data string                               the JSON request body: @file, - for standard input, or the JSON itself
      --dinner[=true|false]                       field dinner of the body: true or false (required)
      --dry-run[=true|false]                      show the request that would be sent, and send nothing
      --enabled[=true|false]                      field enabled of the body: true or false (required)
  -h, --help[=true|false]                         help for create
      --loyalty-points-accrue[=true|false]        field loyaltyPointsAccrue of the body: true or false (required)
      --lunch[=true|false]                        field lunch of the body: true or false (required)
      --max-advance-booking-offset number         field maxAdvanceBookingOffset of the body: a whole number
      --max-age number                            field maxAge of the body: a whole number
      --max-los number                            field maxLOS of the body: a whole number
      --max-total-occupancy number                field maxTotalOccupancy of the body: a whole number
      --min-advance-booking-offset number         field minAdvanceBookingOffset of the body: a whole number
      --min-age number                            field minAge of the body: a whole number
      --min-los number                            field minLOS of the body: a whole number
      --min-total-occupancy number                field minTotalOccupancy of the body: a whole number
      --name text                                 field name of the body: text (required)
      --prepaid[=true|false]                      field prepaid of the body: true or false (required)
      --sell-end-date date                        field sellEndDate of the body: a date, YYYY-MM-DD
      --sell-start-date date                      field sellStartDate of the body: a date, YYYY-MM-DD
      --stay-end-date date                        field stayEndDate of the body: a date, YYYY-MM-DD
      --stay-start-date date                      field stayStartDate of the body: a date, YYYY-MM-DD
```


## wink extranet rate-plan list

Retrieve all rate plans configured for a given property

```text
wink extranet rate-plan list [flags]
```

```text
Retrieve all rate plans configured for a given property. Returns a complete list of rate plan definitions including name, meal inclusions, availability windows, length-of-stay restrictions, occupancy limits, and pricing modifiers. Requires INVENTORY:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/rate-plan/list
```

Examples:

```text
  wink extranet rate-plan list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet rate-plan remove

Permanently remove a rate plan by its identifier from the given property

```text
wink extranet rate-plan remove <rate-plan> [flags]
```

```text
Permanently remove a rate plan by its identifier from the given property. The rate plan must not be in use by any master rates, packages, or add-ons. Requires INVENTORY:WRITE on the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/rate-plan/{ratePlanIdentifier}
```

Examples:

```text
  wink extranet rate-plan remove <rate-plan>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet rate-plan show

Fetch the complete details of a specific rate plan by its identifier for the given property

```text
wink extranet rate-plan show <rate-plan> [flags]
```

```text
Fetch the complete details of a specific rate plan by its identifier for the given property. Includes all restrictions, modifiers, and cancellation policies. Requires INVENTORY:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/rate-plan/{ratePlanIdentifier}
```

Examples:

```text
  wink extranet rate-plan show <rate-plan>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet rate-plan update

Modify an existing rate plan by its identifier for the given property

```text
wink extranet rate-plan update <rate-plan> [flags]
```

```text
Modify an existing rate plan by its identifier for the given property. Allows updates to meal inclusions, availability windows, occupancy restrictions, pricing modifiers, and cancellation policies. Requires INVENTORY:WRITE on the managing entity. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/rate-plan/{ratePlanIdentifier}
```

Examples:

```text
  wink extranet rate-plan update <rate-plan> --data @body.json
```

Options:

```text
      --all-inclusive[=true|false]                field allInclusive of the body: true or false (required)
      --all-inclusive-plus-alcohol[=true|false]   field allInclusivePlusAlcohol of the body: true or false (required)
      --breakfast[=true|false]                    field breakfast of the body: true or false (required)
      --brunch[=true|false]                       field brunch of the body: true or false (required)
      --cancellation-policy-identifier text       field cancellationPolicyIdentifier of the body: text (required)
      --data string                               the JSON request body: @file, - for standard input, or the JSON itself
      --dinner[=true|false]                       field dinner of the body: true or false (required)
      --dry-run[=true|false]                      show the request that would be sent, and send nothing
      --enabled[=true|false]                      field enabled of the body: true or false (required)
  -h, --help[=true|false]                         help for update
      --if-match string                           only if the record still has this version: its version field, sent as the If-Match header
      --loyalty-points-accrue[=true|false]        field loyaltyPointsAccrue of the body: true or false (required)
      --lunch[=true|false]                        field lunch of the body: true or false (required)
      --max-advance-booking-offset number         field maxAdvanceBookingOffset of the body: a whole number
      --max-age number                            field maxAge of the body: a whole number
      --max-los number                            field maxLOS of the body: a whole number
      --max-total-occupancy number                field maxTotalOccupancy of the body: a whole number
      --min-advance-booking-offset number         field minAdvanceBookingOffset of the body: a whole number
      --min-age number                            field minAge of the body: a whole number
      --min-los number                            field minLOS of the body: a whole number
      --min-total-occupancy number                field minTotalOccupancy of the body: a whole number
      --name text                                 field name of the body: text (required)
      --prepaid[=true|false]                      field prepaid of the body: true or false (required)
      --sell-end-date date                        field sellEndDate of the body: a date, YYYY-MM-DD
      --sell-start-date date                      field sellStartDate of the body: a date, YYYY-MM-DD
      --stay-end-date date                        field stayEndDate of the body: a date, YYYY-MM-DD
      --stay-start-date date                      field stayStartDate of the body: a date, YYYY-MM-DD
```
