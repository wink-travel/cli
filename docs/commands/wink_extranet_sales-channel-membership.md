<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet sales-channel-membership

Sales channel membership operations

```text
wink extranet sales-channel-membership [command]
```

Options:

```text
  -h, --help[=true|false]   help for sales-channel-membership
```


## wink extranet sales-channel-membership list-add-on-sales-channels

Returns every sales channel of the property with its current membership for the given add-on, one selectable key/value pair per channel (key = channel ID, label = channel owner, selected = current membership), sorted by label

```text
wink extranet sales-channel-membership list-add-on-sales-channels <add-on> [flags]
```

```text
Returns every sales channel of the property with its current membership for the given add-on, one selectable key/value pair per channel (key = channel ID, label = channel owner, selected = current membership), sorted by label.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/add-on/{addOnIdentifier}/sales-channel/list
```

Examples:

```text
  wink extranet sales-channel-membership list-add-on-sales-channels <add-on>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-add-on-sales-channels
```


## wink extranet sales-channel-membership list-channel-add-ons

Returns the property's add-ons as id/name key-value pairs, suitable for attaching add-on inventory to a sales channel

```text
wink extranet sales-channel-membership list-channel-add-ons [flags]
```

```text
Returns the property's add-ons as id/name key-value pairs, suitable for attaching add-on inventory to a sales channel.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/add-on/list
```

Examples:

```text
  wink extranet sales-channel-membership list-channel-add-ons
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-channel-add-ons
```


## wink extranet sales-channel-membership list-master-rate-pairs

Returns the property's master rates as id/name key-value pairs, suitable for selecting a master rate when configuring inventory

```text
wink extranet sales-channel-membership list-master-rate-pairs [flags]
```

```text
Returns the property's master rates as id/name key-value pairs, suitable for selecting a master rate when configuring inventory.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/master-rate/list
```

Examples:

```text
  wink extranet sales-channel-membership list-master-rate-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-master-rate-pairs
```


## wink extranet sales-channel-membership list-master-rate-sales-channels

Returns every sales channel of the property with its current membership for the given master rate, one selectable key/value pair per channel (key = channel ID, label = channel owner, selected = current membership), sorted by label

```text
wink extranet sales-channel-membership list-master-rate-sales-channels <master-rate> [flags]
```

```text
Returns every sales channel of the property with its current membership for the given master rate, one selectable key/value pair per channel (key = channel ID, label = channel owner, selected = current membership), sorted by label.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/master-rate/{masterRateIdentifier}/sales-channel/list
```

Examples:

```text
  wink extranet sales-channel-membership list-master-rate-sales-channels <master-rate>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-master-rate-sales-channels
```


## wink extranet sales-channel-membership replace-add-on-sales-channels

Replaces the full sales-channel membership of the given add-on with the channel IDs in the request body, then returns the updated list

```text
wink extranet sales-channel-membership replace-add-on-sales-channels <add-on> [flags]
```

```text
Replaces the full sales-channel membership of the given add-on with the channel IDs in the request body, then returns the updated list.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/sales/add-on/{addOnIdentifier}/sales-channel
```

Examples:

```text
  wink extranet sales-channel-membership replace-add-on-sales-channels <add-on> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for replace-add-on-sales-channels
```


## wink extranet sales-channel-membership replace-master-rate-sales-channels

Replaces the full sales-channel membership of the given master rate with the channel IDs in the request body, then returns the updated list

```text
wink extranet sales-channel-membership replace-master-rate-sales-channels <master-rate> [flags]
```

```text
Replaces the full sales-channel membership of the given master rate with the channel IDs in the request body, then returns the updated list.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/sales/master-rate/{masterRateIdentifier}/sales-channel
```

Examples:

```text
  wink extranet sales-channel-membership replace-master-rate-sales-channels <master-rate> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for replace-master-rate-sales-channels
```
