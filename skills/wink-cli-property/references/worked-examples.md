# Worked examples

All commands need an account in force: see the `wink-cli` skill. Ids below are placeholders.

## 1. Rename a room type and take it off sale

```bash
wink extranet guest-room list --jq '.[] | {id, name, active}'
wink extranet guest-room show <room-type>
```

Note the `version`. `patch-essentials` needs every field of its section (see `wink schema extranet guest-room patch-essentials`), so write `essentials.json` with the current values from `show`, changing only `name`; leave out `id` and `version`, the CLI refuses them (exit 2). Then:

```bash
wink extranet guest-room patch-essentials <room-type> --data @essentials.json --if-match <version> --dry-run
```

Check `method` is `PATCH`, the url ends in `/room-type/<id>/essentials`, the `If-Match` header holds your version and the body holds what you meant. Tell the user "rename <old> to <new> on <account>". After approval run it without `--dry-run`. The version has changed now: `show` again before the next write. To stop selling the room, preview and run `patch-active` the same way:

```bash
wink extranet guest-room patch-active <room-type> --active=false --if-match <new-version> --dry-run
```

## 2. Add photos to a room and drop one

```bash
wink extranet guest-room show <room-type> --jq '.multimedias'
wink extranet guest-room upload-media <room-type> --file suite-1.jpg --file suite-2.jpg --dry-run
```

The dry-run shows one multipart entry per file, in order. After approval upload without `--dry-run`, then read `multimedias` again to confirm and to find the id of the photo to drop. Removing asks first, so get the user's approval for that exact photo and preview:

```bash
wink extranet guest-room remove-multimedia <multimedia> --room-type <room-type> --dry-run
```

## 3. A stricter cancellation policy

```bash
wink extranet cancellation-policy list
wink extranet cancellation-policy show <cancellation-policy>
```

Copy the policy into `policy.json`, delete `id` and `version` and any field `wink schema extranet cancellation-policy update` does not list, and set the enum fields to values from that schema. Then:

```bash
wink extranet cancellation-policy update <cancellation-policy> --data @policy.json --if-match <version> --dry-run
```

After approval run it. If the platform refuses the update as stale, someone changed the policy: read again and redo the edit. Rate plans that use this policy are affected by an update, so tell the user before you run it.
