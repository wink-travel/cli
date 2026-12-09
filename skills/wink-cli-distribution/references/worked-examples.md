# Worked examples

All commands need an account in force: see the `wink-cli` skill. Ids are placeholders.

## 1. Lower a channel's commission

```bash
wink extranet sales-channel list-accounts --jq '.[] | {id, ownerIdentifier, commission, enabled, blacklisted}'
wink extranet sales-channel show <sales-channel>
```

Write `channel.json` with `blacklisted`, `commission`, `enabled` and `percentDiscount` only, the three you keep copied from `show`. Preview, check the method is `PATCH`, the url ends in `/extranet/sales/account/<sales-channel>`, the body is exactly the four fields and the `If-Match` header carries the version from `show`:

```bash
wink extranet sales-channel update <sales-channel> --data @channel.json --if-match <version> --dry-run
```

## 2. Decline a request to connect

```bash
wink extranet sales-channel-request list --jq '.[] | {id, ownerName, introductoryMessage, status}'
wink extranet sales-channel-request remove <sales-channel-request> --dry-run
```

Read the request to the user (who asked, with what message). The preview shows `DELETE` on `/extranet/sales-channel/request/<id>` and `destructive` true, so the real run asks first. Use the `id` from the request list, not a channel id.

## 3. Invite an affiliate

```bash
wink extranet affiliate search --take 20 --skip 0
wink extranet affiliate invite --affiliate-email person@example.com --affiliate-name "Example Travel" --hotel-email hotel@example.com --dry-run
```

Search first so you do not invite one that is already there. The preview shows a `POST` to `/extranet/sales/affiliate/invite` with the three fields. The real run sends an email, so confirm the addresses with the user.
