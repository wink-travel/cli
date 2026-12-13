---
name: Task (agent-friendly)
about: A single, well-specified change that a human or an automation agent can pick up without guessing
title: "<type>(<scope>): <one-line summary>"
labels: []
---

<!--
One concern per issue. Epics and audits get declined by automation.
Add the `agent-ready` label only once every section below is filled in, and never together with `Needs triage`.
This repo's constraints are listed below; an agent will follow them, so please read them too.
-->

**Where:** File path(s) or module, e.g. `src/...`

**Problem / goal:**
What is wrong, missing or wanted, and why. Quote the current text, error or behaviour.

**Change wanted:**
The specific outcome. If there are two reasonable interpretations, say which one you mean.

**Source of truth:**
The Wink Platform API contract the CLI calls, the README, and docs/.
<!-- Required for anything about product behaviour, pricing, availability, legal terms or API contracts. Link the spec, schema, doc or file. -->

**Done when:**
- [ ] <specific, checkable outcome>
- [ ] No unrelated files changed

**Stack:** Go, built and released with GoReleaser (signed with cosign), Homebrew distribution. Status: work in progress, tracked in the v1 epic (#27).

**Verify with:**
- `make` targets in the Makefile, `go test ./...`, `golangci-lint run`

**Constraints for this repository:**
- Anything the README marks as *planned* does not exist yet: do not document it as available.
- Follow CONTRIBUTING.md. Do not run GoReleaser, publish or tag.
- Keep CLI output and flags backwards compatible once a version ships; call out breaking changes.

**Out of scope:** hosting, deploy, CI and release configuration, and anything the constraints above rule out.
