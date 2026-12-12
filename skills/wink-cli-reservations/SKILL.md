---
name: wink-cli-reservations
description: Use when the user wants to look at or act on guest bookings and reviews on the Wink Platform, for example "show our upcoming bookings", "find the booking for this guest", "cancel this booking", "request a refund", "resend the confirmation email", "reply to a guest review", "give me a calendar feed of bookings", "make a test booking" or "hold a meeting room for a conference". Covers extranet booking, review, calendar-sync, scheduler and test-booking. Not for sales figures, dashboards or reports (wink-cli-analytics, which keeps booking show-overview), prices, availability or rate plans (wink-cli-rates), rooms, add-ons or cancellation policy content (wink-cli-property), sales channels (wink-cli-distribution), or webhooks and account admin (wink-cli-settings).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.2"
---

# wink-cli-reservations

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to bookings and reviews. All commands here are account-scoped, live in the `extranet` group, and none of them takes `--if-match`.

```bash
wink commands --group extranet --search "booking"
wink schema extranet booking cancel-hotel-booking
```

Ids are not interchangeable: a booking id goes to `booking` commands, a review id to `review show` and `respond-to-review`, an inventory id (room, meeting room, restaurant and so on) to `scheduler`. Take each from the list answer that names it. The `--jq` filters below follow the shape in `wink schema`; look at one answer and adjust.

## Job 1: find and read bookings

1. `list-hotel-bookings` is paged and takes `--state` (one of PAST, PRESENT, FUTURE, CANCELLED, CANCELLED_BY_GUEST, CANCELLED_BY_HOTEL, CANCELLED_BY_ENGINE, ACTIVE), `--search` (traveler name or email), `--page-number` and `--max-results`. Personal data: show the user only what they asked for.
2. `show-hotel-booking` reads one booking.

```bash
wink extranet booking list-hotel-bookings --state FUTURE --max-results 20 --jq '.content[] | {id, bookingCode, bookingStatus, cancellable}'
wink extranet booking list-hotel-bookings --search "guest@example.com"
wink extranet booking show-hotel-booking <booking>
```

`search-hotel-bookings` is a `POST` that only reads: its body has `skip`, `take`, `filter`, `sort` and `group`, and `wink schema` gives the shape of `filter` but not the field names it accepts, so use `--take` and `--skip` or ask the user for the filter. `--paginate` fetches every page.

```bash
wink extranet booking search-hotel-bookings --take 20 --skip 0 --dry-run
```

## Job 2: cancel, refund or re-confirm a booking

1. Read it (`show-hotel-booking`), then ask whether it can be cancelled: `is-cancellable` accounts for the cancellation policy and timing.
2. Cancel needs `cancellationType` (DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT or DISCRETIONARY) and a `reason`. Ask the user for both. Preview, say which booking on which account, and run only after approval. It is marked destructive: with no terminal it refuses without `--yes`.

```bash
wink extranet booking is-cancellable <booking>
wink extranet booking cancel-hotel-booking <booking> --cancellation-type NO_SHOW --reason "Guest did not arrive" --dry-run
```

3. `request-refund` also asks first. Per its help it submits a request that is queued for admin approval rather than refunded immediately. The body needs `type`, `cancelOnRefund` (NONE, CANCEL_ON_SUCCESSFUL_REFUND or CANCEL_REGARDLESS), `description` and `refund`; `refund` is an `amount` and a `currency`: get both from the user and never guess an amount. `CANCEL_REGARDLESS` also cancels the booking: say so to the user.

```json
{ "type": "GUEST_COMPLAINT", "cancelOnRefund": "NONE", "description": "Noise complaint", "refund": { "amount": <amount>, "currency": "<currency>" } }
```

```bash
wink extranet booking request-refund <booking> --data @refund.json --dry-run
```

4. `resend-confirmation-email` mails the traveler again and does not ask first; confirm the booking and say so before running. It requires a body, an empty object:

```bash
wink extranet booking resend-confirmation-email <booking> --data '{}' --dry-run
```

## Job 3: reply to a guest review

`respond-to-review` is in the `booking` group although it works on a review. The reply is public and does not ask first.

1. Find the review: `review search` (body `skip`, `take`, `filter`, `sort`; the schema does not name the fields `filter` accepts, so use `--take` and `--skip`), or `review show-count` for the total.
2. `review show <review>` returns the guest's text and, per its help, the hotel's response if any: read it so you do not overwrite an existing reply.
3. Draft the reply, show it to the user word for word, then preview. The body needs `responseFromHotel`, `approvedText` and `approvedImage` (both booleans); the schema does not explain the two flags, so ask the user.

```bash
wink extranet review search --take 20 --skip 0
wink extranet review show <review>
```

```json
{ "responseFromHotel": "Thank you for staying with us.", "approvedText": true, "approvedImage": false }
```

```bash
wink extranet booking respond-to-review <review> --data @reply.json --dry-run
```

## Job 4: calendar feed and schedule items

1. `calendar-sync show-cal-dav-auth` returns the passkey and the iCalendar feed URL; per its help it fails when CalDAV was never set up. The passkey is a secret: the help does not name the answer's fields, so list only their names first (`--jq 'keys'`), then pick the feed URL field with `--jq`. Give the passkey to the user only if asked and never paste it into logs or notes. `caldav` is the feed itself (confirmed bookings as iCal) and needs the passkey, so calendar apps subscribe to the URL rather than run it.
2. `generate-cal-dav-auth` is a `GET` and not marked destructive, so nothing asks first, yet per its help the old passkey and every subscription using it stop working. Only run it after the user agrees to resubscribe.

```bash
wink extranet calendar-sync show-cal-dav-auth --jq 'keys'
wink extranet calendar-sync generate-cal-dav-auth --dry-run
```

3. `scheduler` keeps calendar items on an inventory id (meeting room, restaurant, spa, activity, attraction, place, guest room, add-on). List a date range (RFC 3339 times), then create, update or remove. `create` needs `type`, `bookingIdentifier`, `attendees`, `start`, `end`, both timezones and `isAllDay`; `update` is a `PUT` with the same minus `type` and `bookingIdentifier`, and the inventory is the `--inventory` flag. `remove-schedule-item` is permanent and asks first.

```bash
wink extranet scheduler list-schedule-items <inventory> --start 2026-03-01T00:00:00Z --end 2026-03-31T00:00:00Z
wink extranet scheduler create-schedule-item <inventory> --data @item.json --dry-run
wink extranet scheduler update-schedule-item <item> --inventory <inventory> --data @item.json --dry-run
wink extranet scheduler remove-schedule-item <item> --inventory <inventory> --dry-run
```

## Job 5: make a test booking

Per its help, `test-booking create` runs a sandbox booking so the property can check that a sales channel returns the expected rates and availability. The body requires `notification`, `query` and `room`: `wink schema extranet test-booking create` shows their shapes. Ask the user for the values, never invent them. `quantity` is optional.

```bash
wink extranet test-booking create --data @testbooking.json --dry-run
```

## Safety

List the destructive commands and treat each as needing explicit approval:

```bash
wink commands --group extranet --json | jq '.[] | select(.destructive) | .command' | grep -E "booking|schedule"
```

Among them are `cancel-hotel-booking`, `request-refund` and `remove-schedule-item` (preview shows `destructive: true`). These are not marked destructive, so nothing asks first: `respond-to-review` (public), `resend-confirmation-email` (mails the guest), `generate-cal-dav-auth` (breaks subscriptions) and `test-booking create`. Before any of them, say which booking or review, on which account, and what will happen.

More: [references/worked-examples.md](references/worked-examples.md).
