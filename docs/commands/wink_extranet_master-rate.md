<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet master-rate

Master rate operations

```text
wink extranet master-rate [command]
```

Options:

```text
  -h, --help[=true|false]   help for master-rate
```


## wink extranet master-rate list

Returns all master rates (combinations of room types and rate plans) configured for the given property

```text
wink extranet master-rate list [flags]
```

```text
Returns all master rates (combinations of room types and rate plans) configured for the given property. Requires INVENTORY:READ permission on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/list
```

Examples:

```text
  wink extranet master-rate list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet master-rate set-perks

Replaces the set of perks (room upgrades, early check-in, etc.) offered with a master rate to incentivize bookings

```text
wink extranet master-rate set-perks <master-rate> [flags]
```

```text
Replaces the set of perks (room upgrades, early check-in, etc.) offered with a master rate to incentivize bookings. Sending an empty list removes all perks. Requires INVENTORY:WRITE permission on the managing entity.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}/perks
```

Examples:

```text
  wink extranet master-rate set-perks <master-rate> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for set-perks
```


## wink extranet master-rate show

Returns a single master rate (combination of room type, rate plan, and optional perks) by its identifier for the given property

```text
wink extranet master-rate show <master-rate> [flags]
```

```text
Returns a single master rate (combination of room type, rate plan, and optional perks) by its identifier for the given property. Requires INVENTORY:READ permission on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}
```

Examples:

```text
  wink extranet master-rate show <master-rate>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet master-rate toggle

Enables or disables a master rate for sale to travelers, without modifying its other configuration

```text
wink extranet master-rate toggle <master-rate> [flags]
```

```text
Enables or disables a master rate for sale to travelers, without modifying its other configuration. Disabled rates remain in the system but are not available for booking. Requires INVENTORY:WRITE permission on the managing entity.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}/toggle
```

Examples:

```text
  wink extranet master-rate toggle <master-rate> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
  -h, --help[=true|false]      help for toggle
```
