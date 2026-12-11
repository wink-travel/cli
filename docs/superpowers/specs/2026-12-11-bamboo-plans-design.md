# Two Bamboo plans instead of four

## Intent

The CLI is one small tool. It has four build plans and two deployment projects, left over partly from the
build-once, deploy-anywhere pattern that we agreed it does not need. Fewer things to look after in Bamboo.

## Approaches

- **A. A release plan and a nightly plan (chosen).** The fewest plans that keep release history apart from
  test history. A broken `master` is seen the next morning, not minutes after the merge.
- **B. A, plus a run on every merge.** Finds breakage at once, but the agent tasks would spend the Claude
  subscription on every merge, as Bamboo cannot cleanly run only some jobs for one trigger.
- **C. One plan for everything.** Scripts would work out why they were started. It mixes the histories and
  reworks the release path.

## The result

| Plan | Trigger | Jobs | Deployment |
|---|---|---|---|
| `WP-CLI` | a `vX.Y.Z` tag | unchanged | **CLI**, unchanged |
| `WS-CLI`, named "CLI nightly" | 02:00, and by hand | checks, smoke, agent | none |

`WS-CLIE`, `WS-CLIA` and the **Staging CLI** deployment are removed.

The three jobs of `WS-CLI`:

- **checks:** `make ci`, then `make snapshot`, so that broken packaging is still found before a release.
- **smoke:** what `WS-CLIE` does today, with its own report artifact and issue.
- **agent:** what `WS-CLIA` does today, with its own artifacts and issue.

The jobs are in one stage, so one failing does not stop the others.

## My calls

- No release candidates: `scripts/rc-version.sh`, its test and `RC_VERSION` are removed.
- A run by hand with a commit that is not on `master` (how a pull request is checked) runs **checks**
  only. **smoke** and **agent** say that they are skipped and pass, so that unmerged code does not act on
  staging or use the Claude subscription.
- The plan keys `WS-CLI` and `WP-CLI` stay, and keep their history.
- `bamboo-specs/README.md`, `CONTRIBUTING.md` and `internal/ci/specs_test.go` follow.

## Not changing

The release plan and its deployment, the test scripts, and who is told about a failure.

## The issue token has a new name

The global variable `GITHUB_PRIVATE_ACCESS_KEY` is now `GITHUB_PRIVATE_ACCESS_KEY_SECRET`, so that Bamboo
hides it. The smoke and agent jobs read the new name.

## By hand, in Bamboo

Removing something from the specs does not delete it, and its history goes when it is deleted.

- **Before the merge:** delete **Staging CLI**, which reads an artifact that `WS-CLI` stops making.
- **After the merge, before the next 02:00:** delete `WS-CLIE` and `WS-CLIA`. Until then they still run on
  their timers.
