#!/usr/bin/env bash
# Keeps one pull request in step with the platform's API specs. Run last by the Bamboo plan "CLI specs" after
# "make specs" and "make generate", with GH_TOKEN set to the token of a bot account that has NO write access
# to this repository: it commits to its own fork and opens the pull request from there, like any outside
# contributor, so a leaked token can do no more here than a stranger can. Merging is left to the owner.
#
#   - Nothing changed in the working tree: an open pull request of the bot is closed (master caught up).
#   - Something changed: the files are committed to the fork, through the API so that GitHub signs the
#     commits, on a temporary branch; only when they are complete is specs/refresh moved onto them, in one
#     step. The pull request is opened, or its title and description replaced.
#   - The pull request already holds exactly these files (the fingerprint in its description): nothing happens.
#
#   refresh-specs-pr.sh <file with the summary of the changes>
set -euo pipefail

repo=wink-travel/cli
base=master
branch=specs/refresh
temporary=specs/refresh-tmp
summary=${1:?usage: refresh-specs-pr.sh <summary file>}
# The only files "make specs" and "make generate" write. Anything else changing is not ours to send.
allowed='^(specs/|internal/cmd/generated/|docs/mcp-migration\.md$)'
# What can be sent in a request without escaping, and what a pull request description may hold (65536).
safe='^[A-Za-z0-9._/-]+$'
limit=60000

die() {
  echo "ERROR: $*" >&2
  exit 1
}

[[ -n "${GH_TOKEN:-}" ]] || die "GH_TOKEN is not set"
[[ -f specs/SOURCE.json ]] || die "run this from the root of the repository, after make specs"

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

sha256() {
  if command -v sha256sum > /dev/null; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# The files that differ from the commit that was checked out: "A path" (new or changed) or "D path".
changes="$scratch/changes"
while IFS= read -r -d '' entry; do
  code=${entry:0:2}
  path=${entry:3}
  [[ "$path" =~ $allowed ]] || die "$path changed, and it is not a spec or generated code"
  [[ "$path" =~ $safe ]] || die "cannot send $path: its name has more than letters, digits and . _ / -"
  if [[ "$code" == *D* ]]; then echo "D $path"; else echo "A $path"; fi
done < <(git status --porcelain=v1 -z --no-renames --untracked-files=all) > "$changes"

bot=$(gh api user --jq .login)
[[ "$bot" =~ ^[A-Za-z0-9-]+$ ]] || die "cannot tell who the token belongs to"
fork="$bot/${repo#*/}"
[[ "$(gh api "repos/$repo" --jq .permissions.push)" != true ]] \
  || die "$bot has write access to $repo: use a bot account with none, or a leaked token could change master"
parent=$(gh api "repos/$fork" --jq .parent.full_name 2> /dev/null) \
  || die "$bot has no fork $fork: fork $repo as $bot once (bamboo-specs/README.md)"
[[ "$parent" == "$repo" ]] || die "$fork is not a fork of $repo"

# The open pull request from the bot's branch, if any. Anyone can open one from a fork branch of the same name.
mine="[.[] | select(.headRepositoryOwner.login == \"$bot\")]"
pr_field() {
  gh pr list --repo "$repo" --head "$branch" --state open --limit 100 --json number,body,headRepositoryOwner \
    --jq "$mine | .[0] | $1 // empty"
}
number=$(pr_field .number)

if [[ ! -s "$changes" ]]; then
  if [[ -n "$number" ]]; then
    gh pr close "$number" --repo "$repo" --comment "$base already has the platform's current specs."
    if gh api "repos/$fork/git/ref/heads/$branch" > /dev/null 2>&1; then
      gh api -X DELETE "repos/$fork/git/refs/heads/$branch" > /dev/null
    fi
    echo "Closed #$number: $base is up to date."
  else
    echo "The specs are up to date."
  fi
  exit 0
fi

# A fingerprint of the files, so that a second run with the same content has nothing to do.
while read -r kind path; do
  if [[ "$kind" == D ]]; then echo "D $path"; else echo "A $path $(sha256 "$path")"; fi
done < "$changes" > "$scratch/files"
fingerprint=$(sha256 "$scratch/files")
if [[ -n "$number" && "$(pr_field .body)" == *"<!-- specs-refresh: $fingerprint -->"* ]]; then
  echo "#$number already holds these files."
  exit 0
fi

version=$(sed -n 's/^  "version": "\([^"]*\)".*/\1/p' specs/SOURCE.json | head -n 1)
[[ "$version" =~ ^[A-Za-z0-9.+-]+$ ]] || die "cannot read the version from specs/SOURCE.json"
title="chore: update API specs to $version"

body="$scratch/body.md"
{
  if [[ ! -s "$summary" ]]; then
    echo "The platform's specs changed, but there is no summary of what changed."
  elif [[ $(wc -c < "$summary") -gt $limit ]]; then
    head -c "$limit" "$summary"
    printf "\n\n(The summary is cut to fit the limit of a pull request description.)"
  else
    cat "$summary"
  fi
  printf '\n\n<!-- specs-refresh: %s -->\n' "$fingerprint"
} > "$body"

head=$(git rev-parse HEAD)
# A temporary branch from the commit that was built: a run that stops halfway leaves it, and the next run
# starts it again, while specs/refresh never holds a partial copy.
if gh api "repos/$fork/git/ref/heads/$temporary" > /dev/null 2>&1; then
  gh api -X DELETE "repos/$fork/git/refs/heads/$temporary" > /dev/null
fi
gh api -X POST "repos/$fork/git/refs" -f "ref=refs/heads/$temporary" -f "sha=$head" > /dev/null

# shellcheck disable=SC2016 # the $names belong to GraphQL
add='mutation($repo: String!, $branch: String!, $head: GitObjectID!, $headline: String!, $path: String!, $content: Base64String!) { createCommitOnBranch(input: {branch: {repositoryNameWithOwner: $repo, branchName: $branch}, expectedHeadOid: $head, message: {headline: $headline}, fileChanges: {additions: [{path: $path, contents: $content}]}}) { commit { oid } } }'
# shellcheck disable=SC2016
delete='mutation($repo: String!, $branch: String!, $head: GitObjectID!, $headline: String!, $path: String!) { createCommitOnBranch(input: {branch: {repositoryNameWithOwner: $repo, branchName: $branch}, expectedHeadOid: $head, message: {headline: $headline}, fileChanges: {deletions: [{path: $path}]}}) { commit { oid } } }'

# One commit per file keeps each request small. A file goes in the request body, not on the command line.
tip=$head
while read -r kind path; do
  request="$scratch/request.json"
  variables=$(printf '"repo":"%s","branch":"%s","head":"%s","headline":"chore(specs): update %s","path":"%s"' \
    "$fork" "$temporary" "$tip" "$path" "$path")
  if [[ "$kind" == D ]]; then
    printf '{"query":"%s","variables":{%s}}' "$delete" "$variables" > "$request"
  else
    base64 < "$path" | tr -d '\n' > "$scratch/content"
    { printf '{"query":"%s","variables":{%s,"content":"' "$add" "$variables"; cat "$scratch/content"; printf '"}}'; } > "$request"
  fi
  tip=$(gh api graphql --input "$request" --jq .data.createCommitOnBranch.commit.oid)
  [[ -n "$tip" && "$tip" != null ]] || die "GitHub did not commit $path"
done < "$changes"

# Complete: now, and only now, the branch of the pull request moves.
if gh api "repos/$fork/git/ref/heads/$branch" > /dev/null 2>&1; then
  gh api -X PATCH "repos/$fork/git/refs/heads/$branch" -f "sha=$tip" -F force=true > /dev/null
else
  gh api -X POST "repos/$fork/git/refs" -f "ref=refs/heads/$branch" -f "sha=$tip" > /dev/null
fi
gh api -X DELETE "repos/$fork/git/refs/heads/$temporary" > /dev/null

if [[ -n "$number" ]]; then
  gh pr edit "$number" --repo "$repo" --title "$title" --body-file "$body"
else
  gh pr create --repo "$repo" --base "$base" --head "$bot:$branch" --title "$title" --body-file "$body"
fi
