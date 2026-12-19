---
name: wink-cli-distribution
description: Use when the user wants to see or change who sells their property on the Wink Platform, e.g. "which channels and affiliates sell my hotel", "who asked to connect", "decline this connection request", "change the commission for this channel", "invite a travel agency as affiliate", "stop selling through this channel", "choose the channels an add-on is sold on" or "switch a promotion on or off for channels". Covers extranet sales-channel (including toggle-promo-availability, toggle-promo-bundle-availability and which channels sell a master rate), sales-channel-membership, sales-channel-request and affiliate. Not for prices, availability, rate plans (master rates too) or promotions (wink-cli-rates), bookings (wink-cli-reservations), affiliate sales reports (wink-cli-analytics), property content (wink-cli-property), the affiliate's own searches, connection requests and links (wink-cli-studio), or webhooks and account administration (wink-cli-settings). Creating a property from a lead (registration) is not covered.
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.6"
---

# wink-cli-distribution

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to sales channels and affiliates. All commands here act on the selected account, which is the property that sells.

```bash
wink commands --group extranet --search "sales-channel"
wink commands --group extranet --search "affiliate"
wink schema extranet sales-channel update
```

Ids are not interchangeable: a sales channel id (`id` in `list-accounts`), an `ownerIdentifier` (the other party), a request id (`sales-channel-request list`) and a master rate id are four different things.

## Job 1: see who sells the property

1. `list-accounts` returns every channel of the property: `id`, `ownerIdentifier`, `commission`, `enabled`, `blacklisted`, `channelDisabled`. `show` returns one.
2. `affiliate search` returns affiliates with their sales metrics. It is a `POST` that only reads. Per its help, filter only on name, urlName, type, city.geoNameId or city.country.geoNameId and sort only on name or createdDate; any other field is rejected. `--take`, `--skip` page it, `--paginate` fetches all.

```bash
wink extranet sales-channel list-accounts --jq '.[] | {id, ownerIdentifier, commission, enabled, blacklisted}'
wink extranet sales-channel show <sales-channel>
wink extranet affiliate search --take 20 --skip 0
wink extranet affiliate show <affiliate-managing-entity>
```

## Job 2: requests to connect

1. `sales-channel-request list` returns the inbound requests awaiting this property's decision (state REQUESTING): `id`, `ownerName`, `ownerIdentifier`, `introductoryMessage`, `status`. Read them to the user.
2. Declining: per its help `sales-channel-request remove` rejects the request. It is marked destructive and asks first.
3. Accepting: no command in this group is described as accepting a request. Do not guess one; tell the user, and ask what they want (see Job 4 for creating a channel).
4. The property can also ask to connect to a supplier: `create` takes `--supplier-identifier`, `--introductory-message` and `--request-type` (only DIRECT_CONNECTION is listed).

```bash
wink extranet sales-channel-request list
wink extranet sales-channel-request remove <sales-channel-request> --dry-run
wink extranet sales-channel-request create --supplier-identifier <supplier> --request-type DIRECT_CONNECTION --introductory-message "Hello" --dry-run
```

## Job 3: change a channel's commission, discount or status

`update` is a `PATCH` whose body requires all four of `blacklisted`, `commission`, `enabled` and `percentDiscount`, so a partial change must resend the other three.

1. Read the channel: `show <sales-channel>`. Note its `version` if the answer has one (`list-accounts` does not show it); that is the `--if-match` value. If `show` returns no version, leave `--if-match` out and tell the user the change is not guarded against a concurrent edit.
2. Write the four fields to `channel.json` with the one value changed. Leave out read-only fields (`id`, `version`, `ownerIdentifier`, `createdDate`, `lastUpdate`, `channelDisabled`): the body rejects fields it does not list. If `show` carries `rateModifierIdentifiers` or `rateModifierBundleIdentifiers`, copy them into the file too; `wink schema` shows each as a list of ids and what leaving them out does is unknown, so ask the user if unsure.
3. Say the old and new values and the channel owner, then preview. A stale version is rejected per the help.

```json
{ "blacklisted": false, "commission": 10, "enabled": true, "percentDiscount": 0 }
```

```bash
wink extranet sales-channel update <sales-channel> --data @channel.json --if-match <version> --dry-run
```

## Job 4: add or end an affiliate relationship

1. Invite by email: `affiliate invite` emails an invitation asking someone to become an affiliate. It needs `--affiliate-email`, `--affiliate-name` and `--hotel-email`. It sends an email, so confirm the addresses with the user.
2. Create a channel directly: `sales-channel create` needs `--owner-identifier` and `--supplier-identifier`.
3. End it: `sales-channel remove` permanently deletes the channel and is destructive. Offer the reversible alternative first: Job 3 with `enabled` false or `blacklisted` true (what these do on the platform is not stated in the help; do not promise more).

```bash
wink extranet affiliate invite --affiliate-email person@example.com --affiliate-name "Example Travel" --hotel-email hotel@example.com --dry-run
wink extranet sales-channel create --owner-identifier <owner> --supplier-identifier <supplier> --dry-run
wink extranet sales-channel remove <sales-channel> --dry-run
```

## Job 5: choose the channels a master rate is sold on

`replace-master-rate-sales-channels` replaces the whole membership with the ids you send (the add-on twin does the same). Read first, then send the full list you want, not only the change.

The list answer gives key (channel id), label (owner) and selected; the filter below assumes a top-level array, so adjust it to the shape returned.

```bash
wink extranet sales-channel-membership list-master-rate-sales-channels <master-rate> --jq '.[] | select(.selected)'
wink extranet sales-channel-membership replace-master-rate-sales-channels <master-rate> --data @members.json --dry-run
wink extranet sales-channel-membership list-add-on-sales-channels <add-on>
wink extranet sales-channel-membership replace-add-on-sales-channels <add-on> --data @members.json --dry-run
```

```json
{ "salesChannelIds": ["<channel-id>", "<channel-id>"] }
```

The add-on pair takes the same `salesChannelIds` body (see its dry-run above).

## Job 6: switch a promotion on or off for channels

Per their help, `toggle-promo-availability <rate-modifier>` and `toggle-promo-bundle-availability <rate-modifier-bundle>` enable or disable one promotion (or promotion bundle) across a batch of the property's sales channels in one call, "based on the supplied update requests". The body is a list of `identifier` and `enabled` pairs (`wink schema` shows it). The schema does not say what `identifier` names, so do not guess: ask the user, or read the id from `show` or `list` output, before sending. `--dry-run` cannot catch a wrong id. Creating or pricing the promotion is wink-cli-rates.

```bash
wink extranet sales-channel toggle-promo-availability <rate-modifier> --data @toggle.json --dry-run
wink extranet sales-channel toggle-promo-bundle-availability <rate-modifier-bundle> --data @toggle.json --dry-run
```

## Safety

```bash
wink commands --group extranet --json | jq -r '.[] | select(.destructive) | .command' | grep -E 'sales-channel|affiliate'
```

Destructive here: `sales-channel remove`, `sales-channel-request remove`, and the two `replace-...-sales-channels` commands. The surprises are the two `replace` commands, which sound like edits but overwrite a whole membership list. Not marked destructive, so nothing asks first: `update`, `create`, `affiliate invite` and `sales-channel-request create`. Before any of them say what changes and on which account (`wink account current`; `wink auth status` shows only the environment and login).

More: [references/worked-examples.md](references/worked-examples.md).
