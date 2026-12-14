<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio connect-with-supplier

Connect with supplier operations

```text
wink studio connect-with-supplier [command]
```

Options:

```text
  -h, --help[=true|false]   help for connect-with-supplier
```


## wink studio connect-with-supplier create-request

Submits a new relationship request from the company to a supplier and returns the persisted request once created

```text
wink studio connect-with-supplier create-request [flags]
```

```text
Submits a new relationship request from the company to a supplier and returns the persisted request once created.

POST /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/request
```

Examples:

```text
  wink studio connect-with-supplier create-request --data @body.json
```

Options:

```text
      --data string                 the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]        show the request that would be sent, and send nothing
  -h, --help[=true|false]           help for create-request
      --introductory-message text   field introductoryMessage of the body: text (required)
      --request-type text           field requestType of the body: text; one of DIRECT_CONNECTION (required)
      --supplier-identifier text    field supplierIdentifier of the body: text (required)
```


## wink studio connect-with-supplier list-requests

Returns all sales-channel relationship requests owned by the given company, across every supplier

```text
wink studio connect-with-supplier list-requests [flags]
```

```text
Returns all sales-channel relationship requests owned by the given company, across every supplier.

GET /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/request/list
```

Examples:

```text
  wink studio connect-with-supplier list-requests
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-requests
```


## wink studio connect-with-supplier re-apply-supplier-request

Re-submits a previously rejected relationship request; permitted only once the 90-day cool-off period has elapsed

```text
wink studio connect-with-supplier re-apply-supplier-request <sales-channel-request> [flags]
```

```text
Re-submits a previously rejected relationship request; permitted only once the 90-day cool-off period has elapsed.

GET /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/request/{salesChannelRequestIdentifier}/re-apply
```

Examples:

```text
  wink studio connect-with-supplier re-apply-supplier-request <sales-channel-request>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for re-apply-supplier-request
```


## wink studio connect-with-supplier remove-request

Removes the relationship request identified by its sales-channel request identifier

```text
wink studio connect-with-supplier remove-request <sales-channel-request> [flags]
```

```text
Removes the relationship request identified by its sales-channel request identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/request/{salesChannelRequestIdentifier}
```

Examples:

```text
  wink studio connect-with-supplier remove-request <sales-channel-request>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-request
```


## wink studio connect-with-supplier show-request

Returns the single relationship request between the given company and a specific supplier managing entity

```text
wink studio connect-with-supplier show-request <supplier-managing-entity> [flags]
```

```text
Returns the single relationship request between the given company and a specific supplier managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/request/supplier/{supplierManagingEntityIdentifier}
```

Examples:

```text
  wink studio connect-with-supplier show-request <supplier-managing-entity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-request
```
