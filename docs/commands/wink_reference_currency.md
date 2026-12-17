<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference currency

Currency operations

```text
wink reference currency [command]
```

Options:

```text
  -h, --help[=true|false]   help for currency
```


## wink reference currency list

(deprecated) Returns the ISO currency codes the platform supports for pricing and exchange-rate lookups

```text
wink reference currency list [flags]
```

```text
Deprecated by the platform.

Returns the ISO currency codes the platform supports for pricing and exchange-rate lookups.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** The supported-currency list is now published as a static reference at https://wink.travel/developers/taxonomy. Hardcode the codes from there rather than fetching them. The /reference-data/fx/** lookups are unaffected.

GET /reference-data/currency/list
```

Examples:

```text
  wink reference currency list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink reference currency list-exchange-rates-for-target-currency

Returns exchange-rate quotes from the given target currency to every supported source currency

```text
wink reference currency list-exchange-rates-for-target-currency <currency> [flags]
```

```text
Returns exchange-rate quotes from the given target currency to every supported source currency.

GET /reference-data/fx/{currency}
```

Examples:

```text
  wink reference currency list-exchange-rates-for-target-currency <currency>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-exchange-rates-for-target-currency
```


## wink reference currency show-exchange-rate

Returns the exchange-rate quote between a specific source and target currency pair, or fails if no quote exists

```text
wink reference currency show-exchange-rate <target-currency> [flags]
```

```text
Returns the exchange-rate quote between a specific source and target currency pair, or fails if no quote exists.

GET /reference-data/fx/{sourceCurrency}/{targetCurrency}
```

Examples:

```text
  wink reference currency show-exchange-rate <target-currency> --source-currency <source-currency>
```

Options:

```text
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for show-exchange-rate
      --source-currency string   source-currency of the path
```
