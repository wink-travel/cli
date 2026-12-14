<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine shopping-cart

Shopping cart operations

```text
wink booking-engine shopping-cart [command]
```

Options:

```text
  -h, --help[=true|false]   help for shopping-cart
```


## wink booking-engine shopping-cart add-item

Add a single room reservation item to the specified cart

```text
wink booking-engine shopping-cart add-item <shopping-cart> [flags]
```

```text
Add a single room reservation item to the specified cart. Prices are recalculated based on the user's detected location. A request that answers with an error stores no change. An item that merely cannot be booked is not an error: it is stored. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

PATCH /api/shopping-cart/{shoppingCartIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart add-item <shopping-cart> --data @body.json
```

Options:

```text
      --bedroom-configuration-identifier text   field bedroomConfigurationIdentifier of the body: text
      --currency text                           field currency of the body: text (required)
      --customization-identifier text           field customizationIdentifier of the body: text (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --end-date date                           field endDate of the body: a date, YYYY-MM-DD
  -h, --help[=true|false]                       help for add-item
      --hotel-identifier text                   field hotelIdentifier of the body: text (required)
      --language text                           field language of the body: text
      --lifestyle text                          field lifestyle of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --nights number                           field nights of the body: a whole number
      --room-rate-identifier text               field roomRateIdentifier of the body: text (required)
      --special-requests text                   field specialRequests of the body: text
      --start-date date                         field startDate of the body: a date, YYYY-MM-DD (required)
      --valid-user[=true|false]                 field validUser of the body: true or false
```


## wink booking-engine shopping-cart create

Open a new shopping cart populated with the supplied list of room items

```text
wink booking-engine shopping-cart create [flags]
```

```text
Open a new shopping cart populated with the supplied list of room items. Prices are calculated based on the user's detected location. A request that answers with an error stores no change. An item that merely cannot be booked is not an error: it is stored. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

POST /api/shopping-cart
```

Examples:

```text
  wink booking-engine shopping-cart create --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create
```


## wink booking-engine shopping-cart delete

Permanently delete the specified shopping cart

```text
wink booking-engine shopping-cart delete <shopping-cart> [flags]
```

```text
Permanently delete the specified shopping cart. Note: carts automatically expire after 1 hour of inactivity, so explicit deletion is optional.

DELETE /api/shopping-cart/{shoppingCartIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart delete <shopping-cart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for delete
```


## wink booking-engine shopping-cart delete-all-carts

Permanently remove every shopping cart belonging to the authenticated user

```text
wink booking-engine shopping-cart delete-all-carts [flags]
```

```text
Permanently remove every shopping cart belonging to the authenticated user.

DELETE /api/shopping-cart
```

Examples:

```text
  wink booking-engine shopping-cart delete-all-carts
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for delete-all-carts
```


## wink booking-engine shopping-cart delete-item

Delete a single room reservation item from the specified cart

```text
wink booking-engine shopping-cart delete-item <shopping-cart-item> [flags]
```

```text
Delete a single room reservation item from the specified cart. The cart total is recalculated automatically. The removal is stored before the remaining cart is priced, so a request that answers with an error may still have removed it: read the cart again. Other items that cannot be booked stay stored; they are not an error. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

DELETE /api/shopping-cart/{shoppingCartIdentifier}/item/{shoppingCartItemIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart delete-item <shopping-cart-item> --shopping-cart <shopping-cart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for delete-item
      --shopping-cart string   shopping-cart of the path
```


## wink booking-engine shopping-cart delete-item-ancillary

Detach an add-on (ancillary such as spa, activity, or service) from a cart item

```text
wink booking-engine shopping-cart delete-item-ancillary <shopping-cart-item-ancillary> [flags]
```

```text
Detach an add-on (ancillary such as spa, activity, or service) from a cart item. The cart total is recalculated automatically. The removal is stored before the remaining cart is priced, so a request that answers with an error may still have removed it: read the cart again. Other items that cannot be booked stay stored; they are not an error. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

DELETE /api/shopping-cart/{shoppingCartIdentifier}/item/{shoppingCartItemIdentifier}/ancillary/{shoppingCartItemAncillaryIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart delete-item-ancillary <shopping-cart-item-ancillary> --shopping-cart <shopping-cart> --shopping-cart-item <shopping-cart-item>
```

Options:

```text
      --dry-run[=true|false]        show the request that would be sent, and send nothing
  -h, --help[=true|false]           help for delete-item-ancillary
      --shopping-cart string        shopping-cart of the path
      --shopping-cart-item string   shopping-cart-item of the path
```


## wink booking-engine shopping-cart empty

Remove all items from the specified cart while preserving the cart itself for future use

```text
wink booking-engine shopping-cart empty <shopping-cart> [flags]
```

```text
Remove all items from the specified cart while preserving the cart itself for future use.

DELETE /api/shopping-cart/{shoppingCartIdentifier}/empty
```

Examples:

```text
  wink booking-engine shopping-cart empty <shopping-cart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for empty
```


## wink booking-engine shopping-cart list

Retrieve all active shopping carts belonging to the authenticated user, with prices recalculated for their detected geographic location and currency

```text
wink booking-engine shopping-cart list [flags]
```

```text
Retrieve all active shopping carts belonging to the authenticated user, with prices recalculated for their detected geographic location and currency. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

GET /api/shopping-cart/list
```

Examples:

```text
  wink booking-engine shopping-cart list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink booking-engine shopping-cart show

Fetch a specific shopping cart by its identifier with item prices recalculated for the user's detected location and preferred currency

```text
wink booking-engine shopping-cart show <shopping-cart> [flags]
```

```text
Fetch a specific shopping cart by its identifier with item prices recalculated for the user's detected location and preferred currency. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

GET /api/shopping-cart/{shoppingCartIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart show <shopping-cart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink booking-engine shopping-cart update-item

Modify an existing cart item (e.g., change dates, room configuration, add-ons)

```text
wink booking-engine shopping-cart update-item <shopping-cart-item> [flags]
```

```text
Modify an existing cart item (e.g., change dates, room configuration, add-ons). Prices are recalculated for the user's location. A request that answers with an error stores no change. An item that merely cannot be booked is not an error: it is stored. An item that cannot currently be booked is listed in unavailableItems with a reason (ROOM_SOLD_OUT, RATE_UNAVAILABLE, NOT_ENOUGH_ROOMS or EXTRA_UNAVAILABLE); it is not in itemList and is in no total, and checkout refuses the cart while it is there. userSpecifiedCurrencyBookingTotal, on each item of itemList and on the cart, counts every room and add-on in the display currency.

PATCH /api/shopping-cart/{shoppingCartIdentifier}/item/{shoppingCartItemIdentifier}
```

Examples:

```text
  wink booking-engine shopping-cart update-item <shopping-cart-item> --shopping-cart <shopping-cart> --data @body.json
```

Options:

```text
      --bedroom-configuration-identifier text   field bedroomConfigurationIdentifier of the body: text
      --currency text                           field currency of the body: text (required)
      --customization-identifier text           field customizationIdentifier of the body: text (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --end-date date                           field endDate of the body: a date, YYYY-MM-DD
  -h, --help[=true|false]                       help for update-item
      --hotel-identifier text                   field hotelIdentifier of the body: text (required)
      --language text                           field language of the body: text
      --lifestyle text                          field lifestyle of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --nights number                           field nights of the body: a whole number
      --room-rate-identifier text               field roomRateIdentifier of the body: text (required)
      --shopping-cart string                    shopping-cart of the path
      --special-requests text                   field specialRequests of the body: text
      --start-date date                         field startDate of the body: a date, YYYY-MM-DD (required)
      --valid-user[=true|false]                 field validUser of the body: true or false
```
