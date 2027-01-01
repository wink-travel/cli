<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking-engine network-map

Network map operations

```text
wink booking-engine network-map [command]
```

Options:

```text
  -h, --help[=true|false]   help for network-map
```


## wink booking-engine network-map show

Returns every property offered to the Wink Network that has a location, with the least a map needs to show it

```text
wink booking-engine network-map show [flags]
```

```text
Returns every property offered to the Wink Network that has a location, with the least a map needs to show it. `price` is the low end of the Wink Network's indicative band: the cheapest night (2 adults, one to three nights) the engine priced over seven consecutive check-in dates starting 21 days out. It is absent when the Network has no band. Prices are indicative only. Only Wink's own hotels are returned unless `supplySources` includes AGGREGATOR: then, where the platform offers aggregator hotels, those of the countries chosen for the map follow with source AGGREGATOR and no price.

GET /api/public/network/map
```

Examples:

```text
  wink booking-engine network-map show
```

Options:

```text
      --currency-code text     query parameter currencyCode: text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
      --supply-sources text    query parameter supplySources: text, may be repeated
```
