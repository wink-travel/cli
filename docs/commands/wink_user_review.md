<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink user review

Review operations

```text
wink user review [command]
```

Options:

```text
  -h, --help[=true|false]   help for review
```


## wink user review populate

Returns the review questionnaire for the given booking, including the available questions and their answer options, scoped to the authenticated user

```text
wink user review populate <booking> [flags]
```

```text
Returns the review questionnaire for the given booking, including the available questions and their answer options, scoped to the authenticated user. A booking can be reviewed once, when it is not cancelled and after its check-out date on the property's calendar; otherwise responds 409.

GET /api/booking/{bookingIdentifier}/review/questions
```

Examples:

```text
  wink user review populate <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for populate
```


## wink user review submit

Submits the authenticated guest's completed review for the given booking and returns the persisted review

```text
wink user review submit <booking> [flags]
```

```text
Submits the authenticated guest's completed review for the given booking and returns the persisted review. A booking can be reviewed once, when it is not cancelled and after its check-out date on the property's calendar; a review cannot be changed afterwards. Responds 201 on success and 409 when the booking cannot be reviewed.

POST /api/booking/{bookingIdentifier}/review
```

Examples:

```text
  wink user review submit <booking> --data @body.json
```

Options:

```text
      --data string               the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]      show the request that would be sent, and send nothing
  -h, --help[=true|false]         help for submit
      --image-identifier text     field imageIdentifier of the body: text
      --message-from-guest text   field messageFromGuest of the body: text
      --room-number text          field roomNumber of the body: text
      --room-rating number        field roomRating of the body: a whole number
      --text text                 field text of the body: text
```
