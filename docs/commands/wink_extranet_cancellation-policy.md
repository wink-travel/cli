<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet cancellation-policy

Cancellation policy operations

```text
wink extranet cancellation-policy [command]
```

Options:

```text
  -h, --help[=true|false]   help for cancellation-policy
```


## wink extranet cancellation-policy create

Creates a new cancellation policy for the given property from the supplied request and returns the persisted policy

```text
wink extranet cancellation-policy create [flags]
```

```text
Creates a new cancellation policy for the given property from the supplied request and returns the persisted policy.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy
```

Examples:

```text
  wink extranet cancellation-policy create --data @body.json
```

Options:

```text
      --advance-cancellation-free-of-charge text                 field advanceCancellationFreeOfCharge of the body: text; one of UNTIL_EIGHTEEN_HUNDRED_HOURS_ON_DAY_OF_ARRIVAL, UNTIL_FOURTEEN_HUNDRED_HOURS_ON_DAY_OF_ARRIVAL, ONE_DAY_BEFORE_ARRIVAL, TWO_DAYS_BEFORE_ARRIVAL, THREE_DAYS_BEFORE_ARRIVAL, FIVE_DAYS_BEFORE_ARRIVAL, SEVEN_DAYS_BEFORE_ARRIVAL, FOURTEEN_DAYS_BEFORE_ARRIVAL, TWENTYONE_DAYS_BEFORE_ARRIVAL, THIRTY_DAYS_BEFORE_ARRIVAL, FOURTY_TWO_DAYS_BEFORE_ARRIVAL, SIXTY_DAYS_BEFORE_ARRIVAL
      --data string                                              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                                     show the request that would be sent, and send nothing
  -h, --help[=true|false]                                        help for create
      --no-show-charge text                                      field noShowCharge of the body: text; one of SAME_AS_CANCELLATION_FEE, ONE_HUNDRED_PERCENT_OF_TOTAL_CHARGE
      --non-refundable-after-deadline-cancellation-charge text   field nonRefundableAfterDeadlineCancellationCharge of the body: text; one of FIRST_NIGHT, TEN_PERCENT, THIRTY_PERCENT, FIFTY_PERCENT, SEVENTY_PERCENT, ONE_HUNDRED_PERCENT
      --non-refundable-cancellation-charge text                  field nonRefundableCancellationCharge of the body: text; one of FIRST_NIGHT, TEN_PERCENT, THIRTY_PERCENT, FIFTY_PERCENT, SEVENTY_PERCENT
      --non-refundable-deadline text                             field nonRefundableDeadline of the body: text; one of ONE_DAY_BEFORE_ARRIVAL, TWO_DAYS_BEFORE_ARRIVAL, THREE_DAYS_BEFORE_ARRIVAL, FIVE_DAYS_BEFORE_ARRIVAL, SEVEN_DAYS_BEFORE_ARRIVAL, FOURTEEN_DAYS_BEFORE_ARRIVAL, TWENTYONE_DAYS_BEFORE_ARRIVAL, THIRTY_DAYS_BEFORE_ARRIVAL, FOURTY_TWO_DAYS_BEFORE_ARRIVAL, SIXTY_DAYS_BEFORE_ARRIVAL
      --refundable[=true|false]                                  field refundable of the body: true or false (required)
      --refundable-cancellation-charge text                      field refundableCancellationCharge of the body: text; one of FIRST_NIGHT, THIRTY_PERCENT, FIFTY_PERCENT, SIXTY_PERCENT, SEVENTY_PERCENT, NINETY_PERCENT, ONE_HUNDRED_PERCENT
```


## wink extranet cancellation-policy is-removable

Checks whether the given cancellation policy can be deleted; a policy still linked to a rate plan is not removable until those associations are cleared first

```text
wink extranet cancellation-policy is-removable <cancellation-policy> [flags]
```

```text
Checks whether the given cancellation policy can be deleted; a policy still linked to a rate plan is not removable until those associations are cleared first.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy/{cancellationPolicyIdentifier}/removable
```

Examples:

```text
  wink extranet cancellation-policy is-removable <cancellation-policy>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for is-removable
```


## wink extranet cancellation-policy list

Returns every cancellation policy defined for the given property

```text
wink extranet cancellation-policy list [flags]
```

```text
Returns every cancellation policy defined for the given property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy/list
```

Examples:

```text
  wink extranet cancellation-policy list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet cancellation-policy remove

Permanently deletes the cancellation policy identified by the given ID from the given property

```text
wink extranet cancellation-policy remove <cancellation-policy> [flags]
```

```text
Permanently deletes the cancellation policy identified by the given ID from the given property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy/{cancellationPolicyIdentifier}
```

Examples:

```text
  wink extranet cancellation-policy remove <cancellation-policy>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet cancellation-policy show

Returns the single cancellation policy identified by the given ID, or a 404 error if it cannot be found for the property

```text
wink extranet cancellation-policy show <cancellation-policy> [flags]
```

```text
Returns the single cancellation policy identified by the given ID, or a 404 error if it cannot be found for the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy/{cancellationPolicyIdentifier}
```

Examples:

```text
  wink extranet cancellation-policy show <cancellation-policy>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet cancellation-policy update

Updates the cancellation policy identified by the given ID for the given property from the supplied request

```text
wink extranet cancellation-policy update <cancellation-policy> [flags]
```

```text
Updates the cancellation policy identified by the given ID for the given property from the supplied request. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/cancellation-policy/{cancellationPolicyIdentifier}
```

Examples:

```text
  wink extranet cancellation-policy update <cancellation-policy> --data @body.json
```

Options:

```text
      --advance-cancellation-free-of-charge text                 field advanceCancellationFreeOfCharge of the body: text; one of UNTIL_EIGHTEEN_HUNDRED_HOURS_ON_DAY_OF_ARRIVAL, UNTIL_FOURTEEN_HUNDRED_HOURS_ON_DAY_OF_ARRIVAL, ONE_DAY_BEFORE_ARRIVAL, TWO_DAYS_BEFORE_ARRIVAL, THREE_DAYS_BEFORE_ARRIVAL, FIVE_DAYS_BEFORE_ARRIVAL, SEVEN_DAYS_BEFORE_ARRIVAL, FOURTEEN_DAYS_BEFORE_ARRIVAL, TWENTYONE_DAYS_BEFORE_ARRIVAL, THIRTY_DAYS_BEFORE_ARRIVAL, FOURTY_TWO_DAYS_BEFORE_ARRIVAL, SIXTY_DAYS_BEFORE_ARRIVAL
      --data string                                              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                                     show the request that would be sent, and send nothing
  -h, --help[=true|false]                                        help for update
      --if-match string                                          only if the record still has this version: its version field, sent as the If-Match header
      --no-show-charge text                                      field noShowCharge of the body: text; one of SAME_AS_CANCELLATION_FEE, ONE_HUNDRED_PERCENT_OF_TOTAL_CHARGE
      --non-refundable-after-deadline-cancellation-charge text   field nonRefundableAfterDeadlineCancellationCharge of the body: text; one of FIRST_NIGHT, TEN_PERCENT, THIRTY_PERCENT, FIFTY_PERCENT, SEVENTY_PERCENT, ONE_HUNDRED_PERCENT
      --non-refundable-cancellation-charge text                  field nonRefundableCancellationCharge of the body: text; one of FIRST_NIGHT, TEN_PERCENT, THIRTY_PERCENT, FIFTY_PERCENT, SEVENTY_PERCENT
      --non-refundable-deadline text                             field nonRefundableDeadline of the body: text; one of ONE_DAY_BEFORE_ARRIVAL, TWO_DAYS_BEFORE_ARRIVAL, THREE_DAYS_BEFORE_ARRIVAL, FIVE_DAYS_BEFORE_ARRIVAL, SEVEN_DAYS_BEFORE_ARRIVAL, FOURTEEN_DAYS_BEFORE_ARRIVAL, TWENTYONE_DAYS_BEFORE_ARRIVAL, THIRTY_DAYS_BEFORE_ARRIVAL, FOURTY_TWO_DAYS_BEFORE_ARRIVAL, SIXTY_DAYS_BEFORE_ARRIVAL
      --refundable[=true|false]                                  field refundable of the body: true or false (required)
      --refundable-cancellation-charge text                      field refundableCancellationCharge of the body: text; one of FIRST_NIGHT, THIRTY_PERCENT, FIFTY_PERCENT, SIXTY_PERCENT, SEVENTY_PERCENT, NINETY_PERCENT, ONE_HUNDRED_PERCENT
```
