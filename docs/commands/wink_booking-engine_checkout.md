<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine checkout

Checkout operations

```text
wink booking-engine checkout [command]
```

Options:

```text
  -h, --help[=true|false]   help for checkout
```


## wink booking-engine checkout direct

Creates initialized bookings and a single Stripe PaymentIntent in one step, preparing the shopping cart for payment

```text
wink booking-engine checkout direct [flags]
```

```text
Creates initialized bookings and a single Stripe PaymentIntent in one step, preparing the shopping cart for payment. Returns the PaymentIntent client secret and ephemeral key needed by the frontend Stripe payment sheet, along with booking confirmation codes and group identifier.

POST /api/checkout
```

Examples:

```text
  wink booking-engine checkout direct --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --ga4-client-id text              field ga4ClientId of the body: text
      --ga4-measurement-id text         field ga4MeasurementId of the body: text
      --ga4-session-id text             field ga4SessionId of the body: text
  -h, --help[=true|false]               help for direct
      --link-identifier text            field linkIdentifier of the body: text
      --redirect-url text               field redirectUrl of the body: text (required)
      --shopping-cart-identifier text   field shoppingCartIdentifier of the body: text (required)
      --source text                     field source of the body: text
```
