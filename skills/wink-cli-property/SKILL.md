---
name: wink-cli-property
description: Use when the user wants to read or edit how their property appears on the Wink Platform, for example "update our hotel profile", "add a room type", "change the room description", "upload photos", "set a cancellation policy" or "add breakfast as an add-on". Covers the property profile, rooms (guest-room), media uploads, cancellation policies and add-ons, and the other inventory such as restaurants, spas, activities, meeting rooms, places, attractions, policies, announcements, recognitions and welcome text. Not for the day-by-day price and availability grid, rate plans or promotions (wink-cli-rates), bookings or reviews (wink-cli-reservations), sales channels (wink-cli-distribution), or webhooks and account admin (wink-cli-settings).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.1"
---

# wink-cli-property

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to property content. All commands here are account-scoped and live in the `extranet` group.

Find commands at runtime, never from memory:

```bash
wink commands --group extranet --search "room type"
wink schema extranet guest-room patch-essentials
```

Rooms, restaurants, spas, activities, meeting rooms, places, attractions and add-ons share one pattern: `list`, `show`, `create`, `update` (a full replace), `remove`, one `patch-<section>` command per section, and `upload-media`. Prefer a `patch-<section>` over `update`: its body is small. A room's base rates and an add-on's prices are fields of those records and are edited here; the grid of prices per date belongs to `wink-cli-rates`. The `--jq` filters below are guesses at the answer's shape: look at the answer once and adjust them.

## Job 1: read and update the property profile

1. Read the record. It has no id argument, the account is the property:

```bash
wink extranet property show-hotel-by-manager --jq '{version}'
```

2. `update-profile` is a `PATCH` whose body takes only these fields: `architecturalStyle`, `hotelCategory`, `locationCategory`, `numberOfRooms`, `segmentCategory`, `stars` (all required), plus `hotelBrand`, `hotelChain`, `licenseNumber`, `website`, `whenBuilt`. Write `profile.json` with just those, never a copy of the whole record: the CLI refuses `id`, `version` or any field not in `wink schema extranet property update-profile` (exit 2, `"id" is not a field of this body`). Keep the `version` for `--if-match`; if the platform refuses the update as stale, `show` again and redo the edit on the fresh copy.
3. Preview, then run after the user's go-ahead:

```bash
wink extranet property update-profile --data @profile.json --if-match <version> --dry-run
```

Other property-level writes have their own commands. Read `wink schema` for each; their bodies take only the fields the schema lists. `welcome-text update` sends a localized `list` of `language`, `name` and `description`: start from the current welcome text so that no language is lost. `welcome-text improve` and `welcome-text suggest-property` return AI text and, per their help, do not save it.

```bash
wink extranet property update-reservations-desk --data @desk.json --if-match <version> --dry-run
wink extranet property update-services --data @services.json --if-match <version> --dry-run
wink extranet lifestyle update --data @lifestyle.json --if-match <version> --dry-run
wink extranet welcome-text update --data @welcome.json --dry-run
wink extranet policy update-property-policy --data @policy.json --if-match <version> --dry-run
```

## Job 2: add or change a room type

1. List and read: `wink extranet guest-room list --jq '.[] | {id, name}'`, then `wink extranet guest-room show <room-type>` and note its `version`.
2. To change one thing, pick the section command (`wink commands --group extranet --search "guest-room patch"`): `patch-essentials` (name, quantity, occupancy, rates), `patch-descriptions`, `patch-amenities`, `patch-active` and more. The body of a section command lists every required field of that section, so repeat the current values you do not change. The `rate` values (`baseRate`, `minRate`) are an `amount` and a `currency`; keep the currency `show` returns.

```bash
wink extranet guest-room patch-essentials <room-type> --data @essentials.json --if-match <version> --dry-run
wink extranet guest-room patch-active <room-type> --active=false --if-match <version> --dry-run
```

3. `guest-room update` replaces the whole room and requires about thirty fields. If you use it, start from `show`, strip every field `wink schema extranet guest-room update` does not list (`id`, `version`, audit fields) and keep the version for `--if-match`.
4. A new room: `create` needs the same full body. `create-draft` takes no body and makes an empty DRAFT whose id you then fill with `patch-<section>` commands; per its help the room stays a draft until its sections are complete.

```bash
wink extranet guest-room create-draft --dry-run
```

## Job 3: upload media

`--file` is repeatable, files go in the order given, and a large file may need a longer `--timeout`. Property photos and a room's photos are different commands; the room one takes the room id:

```bash
wink extranet media upload-multipart-files --file lobby.jpg --file pool.jpg --dry-run
wink extranet guest-room upload-media <room-type> --file suite.jpg --dry-run
```

The dry-run lists each file's name, size and type; check the order. Other things have the same `upload-media` command (`spa`, `restaurant`, `add-on upload-binary-media`). Trap: `patch-multimedia` and `media update-list` save the whole media list, so a partial list can drop the rest (copy the current list from `show` and edit it), and neither asks first. To remove one file use `remove-multimedia`, which asks first (the id is the argument, the room a flag):

```bash
wink extranet guest-room patch-multimedia <room-type> --data @media.json --if-match <version> --dry-run
wink extranet media update-list --data @media.json --if-match <version> --dry-run
```

```bash
wink extranet guest-room remove-multimedia <multimedia> --room-type <room-type> --dry-run
```

## Job 4: set a cancellation policy

1. `wink extranet cancellation-policy list`. Only `refundable` is required; the other fields are enums, listed by `wink schema extranet cancellation-policy create`: use those values exactly.
2. Create, or update with the `version` of the policy you read (`show`); update is a full `PUT`, so strip `id` and `version` from the body first:

```bash
wink extranet cancellation-policy create --data @policy.json --dry-run
wink extranet cancellation-policy update <cancellation-policy> --data @policy.json --if-match <version> --dry-run
```

3. A rate plan points at a policy with its `cancellationPolicyIdentifier` (see `wink-cli-rates`). Per its help, `is-removable` says whether the policy can be deleted, and one still linked to a rate plan cannot:

```bash
wink extranet cancellation-policy is-removable <cancellation-policy>
wink extranet cancellation-policy remove <cancellation-policy> --dry-run
```

## Job 5: add an add-on

1. `wink extranet add-on list --jq '.[] | {id, name, active}'`; for a change, `show` it and note the `version`.
2. Create needs `name`, `active`, `basePrice`, `commissionable`, `descriptions`, `featuredInd`, `mandatory`, `pricingType` (enum, for example `PER_STAY`, `PER_PERSON_PER_NIGHT`) and `requiresTimeSlot`. `roomTypeIds` and `ratePlanIds` limit where it applies; they are ids of different things. Copy the shape of `basePrice` and `descriptions` from `show` of an existing add-on or ask the user.
3. Prefer a `patch-<section>` to change one thing:

```bash
wink extranet add-on create --data @addon.json --dry-run
wink extranet add-on patch-active <add-on> --active=false --if-match <version> --dry-run
wink extranet add-on remove <add-on> --dry-run
```

More: [references/worked-examples.md](references/worked-examples.md).

## Safety

List the destructive commands here and treat each as needing explicit approval:

```bash
wink commands --group extranet --json | jq '.[] | select(.destructive)'
```

Every `remove`, `remove-multimedia` and `media remove-list` is among them (the jq listing shows them all); preview with `--dry-run` (it shows `destructive: true`). Content edits (`update`, `patch-*`, `create`, uploads) are not marked destructive, so nothing asks first: before one, say which property (`wink account current`), which room or item and which fields will change.
