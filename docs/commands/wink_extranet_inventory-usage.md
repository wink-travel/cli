<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet inventory-usage

Inventory usage operations

```text
wink extranet inventory-usage [command]
```

Options:

```text
  -h, --help[=true|false]   help for inventory-usage
```


## wink extranet inventory-usage show-activity-usage

Aggregates every affiliate sales channel currently selling the given activity

```text
wink extranet inventory-usage show-activity-usage <activity> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given activity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/activity/{activityIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-activity-usage <activity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-activity-usage
```


## wink extranet inventory-usage show-add-on-usage

Aggregates every affiliate sales channel currently selling the given add-on

```text
wink extranet inventory-usage show-add-on-usage <add-on> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given add-on.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/add-on/{addOnIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-add-on-usage <add-on>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-add-on-usage
```


## wink extranet inventory-usage show-attraction-usage

Aggregates every affiliate sales channel currently selling the given attraction

```text
wink extranet inventory-usage show-attraction-usage <attraction> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given attraction.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/attraction/{attractionIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-attraction-usage <attraction>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-attraction-usage
```


## wink extranet inventory-usage show-meeting-room-usage

Aggregates every affiliate sales channel currently selling the given meeting room

```text
wink extranet inventory-usage show-meeting-room-usage <meeting-room> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given meeting room.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/meeting-room/{meetingRoomIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-meeting-room-usage <meeting-room>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-meeting-room-usage
```


## wink extranet inventory-usage show-place-usage

Aggregates every affiliate sales channel currently selling the given place

```text
wink extranet inventory-usage show-place-usage <place> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given place.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/place/{placeIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-place-usage <place>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-place-usage
```


## wink extranet inventory-usage show-rate-plan-usage

Aggregates every affiliate sales channel currently selling the given rate plan

```text
wink extranet inventory-usage show-rate-plan-usage <rate-plan> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given rate plan.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/rate-plan/{ratePlanIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-rate-plan-usage <rate-plan>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-rate-plan-usage
```


## wink extranet inventory-usage show-restaurant-usage

Aggregates every affiliate sales channel currently selling the given restaurant

```text
wink extranet inventory-usage show-restaurant-usage <restaurant> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given restaurant.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/restaurant/{restaurantIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-restaurant-usage <restaurant>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-restaurant-usage
```


## wink extranet inventory-usage show-room-type-usage

Aggregates every affiliate sales channel currently selling the given room type

```text
wink extranet inventory-usage show-room-type-usage <room-type> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given room type.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/room-type/{roomTypeIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-room-type-usage <room-type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-room-type-usage
```


## wink extranet inventory-usage show-spa-usage

Aggregates every affiliate sales channel currently selling the given spa

```text
wink extranet inventory-usage show-spa-usage <spa> [flags]
```

```text
Aggregates every affiliate sales channel currently selling the given spa.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/inventory-usage/spa/{spaIdentifier}
```

Examples:

```text
  wink extranet inventory-usage show-spa-usage <spa>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-spa-usage
```
