# Worked examples

All commands need an account in force: see the `wink-cli` skill. Ids below are placeholders.

## 1. Cancel a no-show booking

```bash
wink extranet booking list-hotel-bookings --search "guest@example.com" --jq '.content[] | {id, bookingCode, bookingStatus, cancellable}'
wink extranet booking show-hotel-booking <booking>
wink extranet booking is-cancellable <booking>
```

Confirm with the user that it is the right booking. Then preview:

```bash
wink extranet booking cancel-hotel-booking <booking> --cancellation-type NO_SHOW --reason "Guest did not arrive" --dry-run
```

Check `method` is `PATCH`, the url ends in `/booking/<id>/cancel`, `destructive` is `true` and the body holds `cancellationType` and `reason`. Tell the user "cancel booking <code> on <account> as NO_SHOW". After approval run it without `--dry-run`, with `--yes` only when no terminal is attached. If the user also wants money back, that is a separate request (`request-refund`, queued for admin approval per its help) with its own preview and its own approval.

## 2. Reply to a review

```bash
wink extranet review search --take 20 --skip 0
wink extranet review show <review>
```

Read the guest's text and any existing hotel response. Write `reply.json` with `responseFromHotel`, `approvedText` and `approvedImage`, show the wording to the user, then:

```bash
wink extranet booking respond-to-review <review> --data @reply.json --dry-run
```

Check the url ends in `/review/<id>/response` and the body is what you showed. The reply is public and nothing asks first, so run it for real only after approval.

## 3. Block a meeting room for an event

```bash
wink extranet scheduler list-schedule-items <meeting-room> --start 2026-03-01T00:00:00Z --end 2026-03-31T00:00:00Z
wink extranet scheduler create-schedule-item <meeting-room> --data @item.json --dry-run
```

`item.json` holds `type` (`MEETING_ROOM`), `bookingIdentifier`, `attendees`, `start`, `end`, `startTimezone`, `endTimezone` and `isAllDay`. Check no listed item overlaps, and that the preview shows the dates you meant. To move or resize the item later, preview `update-schedule-item <item> --inventory <meeting-room> --data @item.json` (drop `type` and `bookingIdentifier` from the body); to delete it, `remove-schedule-item` asks first.
