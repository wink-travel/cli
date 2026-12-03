# Four small bugs: #37, #39, #40, #45 (design)

Status: approved. Size: a small change (four independent fixes, one branch, one PR, one commit each).

## Why

Scripts and agents branch on exit codes and on what a failure says. Four places say the wrong thing or act too early: a rate limit that exits 1, a login saved before the output is found to be unusable, advice that logs in another profile, and a gateway failure on a write that does not say the write may have happened.

## Approaches

One way fits each bug (the issues name the cause and the expected behavior), so they are fixed as stated. Fixed together on one branch (my call: they are small, share the auth and error code, and are reviewed more cheaply once). The only open choice was which statuses count for #45; the user went with the proposal below.

## Design

- **#37.** `RequestCode` (`internal/auth/device.go`) treats an answer with an `error` field as an OAuth refusal only when its status is not 429 and not 5xx; those are left to the error the HTTP client already returned (exits 6 and 7). Other refusals are unchanged. `poll.go` and `refresh.go` need no change.
- **#39.** `loginRun.prepare` calls `output.Check(session.options(cmd))` first, so a bad `--jq` or `--template` is exit 2 before any server is asked and before anything is stored. Other commands that change something before they render are checked with a test each; any that does is fixed the same way.
- **#40.** `platformFrom` wraps the token source so that every failure to get a login goes through `adviceFor(...).explained`, which names `--profile` when the command line did. Every command that calls the platform (`account`, `api`, resource commands) then gives the same advice as `auth token` and `auth status`. A message that suggests the login without being about a missing one (the unsaved-login note of a refresh, the unreadable-store note) is reworded by the same advice, keeping its code and cause; the text that is shown during the login itself (`poll.go`) stays.
- **#45.** `unfinishedWrite` also adds "the POST may have reached the platform…" to an answer with status 502 or 504 for a method that changes data (not GET or HEAD), unless the request never left (for example the sign-in server failed the refresh of the login: `api.NeverSent`). The exit stays 7. 500 and 503 do not count: they are the platform's own answers about its own failure or about not starting. The rule is a comment on the function.

## Goals, non-goals

- Goals: the acceptance criteria of #37, and the expected behavior of #39, #40 and #45.
- Non-goals: other exit-code changes, a new flag, changing retries or the retry policy for 502/504.
- Anti-goal: a message that quotes a server body or a value.

## Tests (public repo: fakes only; no real keychain, browser or wink.travel server)

Written first, each seen failing: #37 a 429 and a 5xx with an `error` body exit 6 and 7 (and a 400 with one still exits 1); #39 a bad `--jq` and a bad `--template` on `auth login` exit 2 with no request to the sign-in server and nothing stored; #40 `--profile other` advice names `--profile other` on `account list`, `api` and a resource command, and the default profile's advice is unchanged; #45 502 and 504 on POST/PUT/PATCH/DELETE carry the warning, GET/HEAD and 500/503 do not.

## As built

- #45: the rule is `mayHaveBeenCarriedOut(err, status)`: never when `api.NeverSent`, else no answer after sending, or 502 or 504.
- #40: `advisedSource` wraps the token source; `profileAdvice.withProfile` rewords the login command in other login-related messages when the profile was named. `refresh.go` uses `failedByServer` too.
