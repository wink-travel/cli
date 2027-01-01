<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet affiliate

Affiliate operations

```text
wink extranet affiliate [command]
```

Options:

```text
  -h, --help[=true|false]   help for affiliate
```


## wink extranet affiliate invite

Email an invitation asking a user to become an affiliate of the given account

```text
wink extranet affiliate invite [flags]
```

```text
Email an invitation asking a user to become an affiliate of the given account. Requires MARKETING:WRITE.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sales/affiliate/invite
```

Examples:

```text
  wink extranet affiliate invite --data @body.json
```

Options:

```text
      --affiliate-email text   field affiliateEmail of the body: text (required)
      --affiliate-name text    field affiliateName of the body: text (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for invite
      --hotel-email text       field hotelEmail of the body: text (required)
```


## wink extranet affiliate search

Return a page of accounts the property is not yet connected to, filtered by the supplied grid criteria

```text
wink extranet affiliate search [flags]
```

```text
Return a page of accounts the property is not yet connected to, filtered by the supplied grid criteria. The sales figures are each account's totals across all properties, not its sales for the given account. Filter only on name, urlName, type, city.geoNameId or city.country.geoNameId, and sort only on name or createdDate; any other field is a 400.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sales/affiliate/grid
```

Examples:

```text
  wink extranet affiliate search --data @body.json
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


## wink extranet affiliate show

Retrieve a single affiliate's company details and booking sales metrics by identifier

```text
wink extranet affiliate show <affiliate-managing-entity> [flags]
```

```text
Retrieve a single affiliate's company details and booking sales metrics by identifier. The by-property breakdown covers only your own property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/affiliate/{affiliateManagingEntityIdentifier}
```

Examples:

```text
  wink extranet affiliate show <affiliate-managing-entity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
