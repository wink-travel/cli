# Vendoring the OpenAPI specs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `make specs` keeps a checked, pinned copy of the platform's published specs, and a daily Bamboo plan opens a pull request when they change.

**Architecture:** `internal/specs` fetches, checks, compares and writes; `internal/specs/publish` talks to GitHub from a bot's fork; `internal/specs/specsctl` is the thin command that `make` and Bamboo run.

**Tech Stack:** Go 1.26 standard library only. Bamboo YAML Specs. No new dependency.

**Spec:** `docs/superpowers/specs/2026-11-30-vendor-specs-design.md`

**Two parts, two pull requests.** Part 1 (Tasks 1-3) delivers `make specs` and the committed specs, and unblocks #13. Part 2 (Tasks 4-6) adds the daily refresh and cannot start until the bot account exists.

## Global Constraints
- Public repository: no secret in code, tests, logs or Bamboo specs. Test tokens are obvious fakes.
- Tests never contact wink.travel or GitHub; they use `httptest`.
- Coverage at least 80% per package; files under 400 lines, functions under 50.
- Source: `https://wink.travel/api/downloads/<name>.json`.
- Groups, exactly: `booking-engine`, `channel-manager`, `extranet`, `link-manager`, `payment`, `reference`, `settings`, `social`, `studio`, `travel-agent`, `user`, `webhooks`. Never `partner`.
- All or nothing: a failure writes nothing.
- `make ci` passes at the end of every task. Commits are signed.

## Review Focus
1. One download answers 200 with an HTML maintenance page: nothing is written, and the file is named.
2. A deploy in progress serves two versions: nothing is written.
3. A Windows checkout with `core.autocrlf`: the committed checksums still match.
4. A redirect to another host: refused.
5. A truncated download (shorter than `Content-Length`): an error, never a shorter spec.

---

## Part 1

### Task 1: Checking and comparing specs

**Files:** Create `internal/specs/spec.go`, `internal/specs/compare.go`, `internal/specs/summary.go`; Test `internal/specs/spec_test.go`, `internal/specs/compare_test.go`

**Interfaces — Produces:**
```go
var Groups []string // the 12, sorted
type Operation struct { Method, Path, ID string }
type Spec struct { Version string; Operations []Operation }
func Read(body []byte) (Spec, error)           // the checks of the design
type Move struct { From, To Operation }
type Change struct { Group string; Added, Removed []Operation; Renamed, Moved []Move }
func Compare(old, new map[string]Spec) []Change // by group name; only groups with a difference
func Summary(oldVersion, newVersion string, changes []Change) string // Markdown
```

- [ ] **Step 1: Write the failing tests.**
```go
func TestRead(t *testing.T)        // version and operations, sorted by path then method; "parameters" and "x-" keys under a path are not operations
func TestReadRefuses(t *testing.T) // not JSON; "<html>"; "openapi":"2.0"; no info.version; no paths; an operation without operationId;
  // the same operationId twice; "$ref":"#/components/schemas/Missing"; "$ref":"other.json#/x"
func TestReadFollowsEscapedRefs(t *testing.T) // "#/paths/~1a/get" and "~0" resolve
func TestCompare(t *testing.T)     // added, removed, renamed (same method and path), moved (same id elsewhere), unchanged group left out,
  // a whole group added or removed
func TestSummary(t *testing.T)     // names both versions and each operation as "GET /a (id)"; no changes → "No operations were added, removed, renamed or moved.";
  // a lower new version → a line saying it is older
```
- [ ] **Step 2:** `go test ./internal/specs` — Expected: build failure.
- [ ] **Step 3: Implement.** Versions compare by their dot-separated numbers.
- [ ] **Step 4:** `make ci` — Expected: passes.
- [ ] **Step 5: Commit** `feat: check and compare OpenAPI specs`.

### Task 2: Fetching and writing

**Files:** Create `internal/specs/fetch.go`, `internal/specs/store.go`, `internal/specs/specsctl/main.go`; Test `internal/specs/fetch_test.go`, `internal/specs/store_test.go`, `internal/specs/specsctl/main_test.go`

**Interfaces:** Consumes Task 1. Produces:
```go
const DefaultBase = "https://wink.travel/api/downloads"
type File struct { Group string; Body []byte; LastModified time.Time; Spec Spec }
func Fetch(ctx context.Context, client *http.Client, base string) ([]File, error) // all 12, each Read, one version
type Source struct { Base, Version string; LastModified time.Time; Files map[string]string } // SHA-256 hex by group
func Load(dir string) (Source, map[string]Spec, error) // zero values when dir has no SOURCE.json; verifies checksums
func Write(dir, base string, files []File) (changed bool, err error) // all or nothing
// specsctl
func run(ctx context.Context, args []string, env func(string) string, out, errOut io.Writer) int
//   fetch -dir specs [-base URL] [-summary FILE]
```

- [ ] **Step 1: Write the failing tests.**
```go
func TestFetch(t *testing.T)          // asks for the 12 names, never partner; keeps bytes exactly; latest Last-Modified
func TestFetchRefuses(t *testing.T)   // Review Focus 1, 2, 4, 5; 404; plain http to a host that is not loopback; a file over 64 MiB
func TestWrite(t *testing.T)          // 12 files and SOURCE.json with sorted keys and no fetch time; a stray old.json is removed
func TestWriteUnchanged(t *testing.T) // same checksums, newer Last-Modified → changed=false, nothing touched
func TestWriteAllOrNothing(t *testing.T) // an unwritable parent → error, old content intact, no temporary directory left
func TestLoadRefusesATamperedFile(t *testing.T)
func TestRunFetch(t *testing.T)       // against httptest: exit 0, summary file written; a failure → exit 1, message names the file
```
- [ ] **Step 2:** `go test ./internal/specs/...` — Expected: build failure.
- [ ] **Step 3: Implement.** `Write` builds a sibling temporary directory and swaps it with `dir` by renaming. HTTPS is required unless the host is loopback. Redirects stay on the same scheme and host.
- [ ] **Step 4:** `make ci` — Expected: passes.
- [ ] **Step 5: Commit** `feat: download the published specs`.

### Task 3: The first copy

**Files:** Modify `Makefile`, `README.md`, `CONTRIBUTING.md`; Create `.gitattributes`, `specs/` (12 files and `SOURCE.json`), `internal/specs/committed_test.go`

- [ ] **Step 1: Write the failing test** `TestCommittedSpecs`: `Load("../../specs")` succeeds, has all of `Groups` and nothing else, and every spec has the recorded version.
- [ ] **Step 2:** `go test ./internal/specs -run Committed` — Expected: FAIL, no specs.
- [ ] **Step 3:** `specs/*.json linguist-generated=true -text` in `.gitattributes`; `make specs` runs `go run ./internal/specs/specsctl fetch -dir specs`; run it.
  Expected: 13 files; the version is the same in all.
- [ ] **Step 4:** Run `make specs` again. Expected: "nothing changed", `git status` shows no further change. Search the downloaded files for secret-shaped strings and report anything beyond the known made-up key.
- [ ] **Step 5:** README: the download page replaces the link to the private `docs` repository, and `make specs` is no longer "planned". CONTRIBUTING: never edit `specs/` by hand.
- [ ] **Step 6:** `make ci` — Expected: passes.
- [ ] **Step 7: Commit** `feat: vendor the published API specs`.

---

## Part 2

**Before Task 4, the maintainer:** creates the bot GitHub account, forks `wink-travel/cli` with it, and makes a classic token with only `public_repo`.

### Task 4: Trial with the real account

**Files:** Create `scripts/specs-trial.sh`

- [ ] **Step 1:** Write a script that reads `CLI_SPECS_SECRET` from the environment and, with it: makes a branch on the fork; commits a 6.5 MB dummy file with `createCommitOnBranch`; prints whether GitHub reports the commit as verified; opens a pull request titled `chore: trial, please ignore`; closes it and deletes the branch. It never prints the token.
- [ ] **Step 2:** The maintainer runs it. Expected: verified `true`, a pull request opened and closed.
  **If any of the three fails, stop:** the design falls back to a daily check without a token.
- [ ] **Step 3: Commit** `chore: try out publishing from a fork`.

### Task 5: Publishing

**Files:** Create `internal/specs/publish/github.go`, `internal/specs/publish/publish.go`; Modify `internal/specs/specsctl/main.go`; Test `internal/specs/publish/publish_test.go`; Delete `scripts/specs-trial.sh`

**Interfaces:** Consumes `specs.Load`, `specs.Compare`, `specs.Summary`. Produces:
```go
type Options struct { API, GraphQL, Upstream, Base, Token, Dir string; Client *http.Client }
// Upstream "wink-travel/cli", Base "master"
func Publish(ctx context.Context, o Options, log io.Writer) error
// specsctl: publish -dir specs ; token from CLI_SPECS_SECRET or bamboo_CLI_SPECS_SECRET
```

- [ ] **Step 1: Write the failing tests** against a fake GitHub that keeps refs, files and pull requests.
```go
func TestNothingToDo(t *testing.T)            // same as master, no pull request → only reads
func TestCloseWhenMasterCaughtUp(t *testing.T) // same as master, one open → closed
func TestOpensAPullRequest(t *testing.T)      // fork master synced; commits built on a temporary branch, one per changed file;
  // specs/refresh created; temporary branch deleted; PR head "<bot>:specs/refresh", title "chore: update API specs to 2.0.0", body is the summary
func TestUpdatesThePullRequest(t *testing.T)  // specs/refresh moved once, forced; title and body replaced; no second PR
func TestLeavesAnIdenticalPullRequest(t *testing.T)
func TestNeverPartial(t *testing.T)           // the third commit fails → specs/refresh unmoved, temporary branch deleted, exit error
func TestNeverMergesOrApproves(t *testing.T)  // across all tests, no request to /merge or /reviews
func TestTokenStaysSecret(t *testing.T)       // not in the log or any error, also when the server echoes it
func TestLongSummaryIsCut(t *testing.T)       // body at most 65000 characters, saying it was cut
func TestUnsignedCommitIsAnError(t *testing.T)
```
- [ ] **Step 2:** `go test ./internal/specs/...` — Expected: build failure.
- [ ] **Step 3: Implement.** REST for refs, contents and pull requests; `merge-upstream` to sync the fork; GraphQL `createCommitOnBranch` for commits. "Same" means equal `SOURCE.json` checksums.
- [ ] **Step 4:** `make ci` — Expected: passes.
- [ ] **Step 5: Commit** `feat: open a pull request when the specs change`.

### Task 6: The Bamboo plan

**Files:** Modify `bamboo-specs/bamboo.yml`, `bamboo-specs/README.md`, `internal/ci/specs_test.go`

- [ ] **Step 1: Write the failing tests** in `internal/ci`: a plan `WS-CLISPECS` exists with a cron trigger and `create: manually`; `CLI_SPECS_SECRET` appears only as `$bamboo_CLI_SPECS_SECRET`, only in that plan, and its script runs nothing but `make specs` and `specsctl publish`. The existing branch-plan count becomes 3.
- [ ] **Step 2:** `go test ./internal/ci` — Expected: FAIL.
- [ ] **Step 3:** Add the plan (daily, 06:00 server time; `. scripts/ci-env.sh staging`; failure email as the others). README: the table row, the bot account, the token and its expiry, the variable, the scan.
- [ ] **Step 4:** `make ci` — Expected: passes.
- [ ] **Step 5: Commit** `ci: refresh the specs daily`.

**After merge, the maintainer:** adds the plan variable, validates and scans the specs in Bamboo, and runs the plan once. The cron syntax and the variable's environment name can only be confirmed there. #12 stays open until a real change has produced a pull request.
