<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet geo-location

Geo location operations

```text
wink extranet geo-location [command]
```

Options:

```text
  -h, --help[=true|false]   help for geo-location
```


## wink extranet geo-location update

Updates the property's map coordinates

```text
wink extranet geo-location update [flags]
```

```text
Updates the property's map coordinates. Note: x = longitude, y = latitude, type = Point, coordinates = [longitude, latitude]. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/location
```

Examples:

```text
  wink extranet geo-location update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
