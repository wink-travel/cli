---
name: wink-cli
description: Use the wink command-line tool to work with the Wink platform. Use when the user asks to run wink commands, inspect Wink resources or script against the Wink API.
license: Apache-2.0
compatibility: Requires the wink CLI on the PATH and network access to the Wink API.
metadata:
  version: "0.1.0"
---

# wink-cli

<!-- exit-codes:begin -->

| Code | Meaning |
| --- | --- |
| 0 | success |
| 1 | general error |
| 2 | usage or validation error |
| 3 | authentication required (log in again) |
| 4 | forbidden: not a member of that account, or a missing scope |
| 5 | not found |
| 6 | rate limited |
| 7 | server error |

<!-- exit-codes:end -->
