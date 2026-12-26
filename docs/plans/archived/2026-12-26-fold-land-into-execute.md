---
template_version: 0.3.0
created_at: "2026-12-26T23:01:12+08:00"
approved_at: "2026-12-26T23:01:36+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Keep authorized merges and recovery in Execute

## Goal

An agent can finish or resume an authorized merge using Execute alone.
Keep the separate merge decision visible when the Land skill goes away.

### Decisions and Constraints

- The controller owns this PR's merge decision and merge. In the shipped
  workflow, act on delegated authority within scope and ask only its owner
  for missing decisions.
- Remove the managed skill through normal refresh. Keep both land commands
  and all workflow states. Leave Discovery to the separate Plan change.

## Scope

### In Scope

- Execute guidance, managed instructions, generated copies, README,
  resource tests, upgrade checks and agent trials.

### Out of Scope

- CLI changes, release work and edits to downstream repositories.

## Acceptance Criteria

- [x] Execute stops without merge authority. An authorized agent checks
  the PR, reviewed candidate, CI, sync and mergeability, handles drift and
  records a verified merge before cleanup. Resuming before or after the
  record finishes once, confirms idle and distinguishes rollout status.
- [x] New installs and refreshes from v0.7.0 on Codex and Claude Code route
  merges to Execute, omit managed Land and preserve local resources. After
  integrating the Plan change the pack contains only Plan, Execute,
  Reviewer and Explain.

## Review Focus

- Does an agent with plan approval alone treat a green PR as permission?
  After an interrupted merge, can it skip a check or try to merge twice?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Consolidate merge guidance

- Done: [x]
- Outcome: Execute covers authorization, readiness, recovery and handoff.
- Covers: Criterion 1
- Check: Exercise the installed guidance with fresh agents on missing and
  delegated authority, changed evidence and interrupted merges.

### Step 2: Verify distribution and refresh

- Done: [x]
- Outcome: Both layouts retire the managed package and keep local content.
- Covers: Criterion 2
- Check: Test preview and removal, sync generated files and compare installs
  before and after integrating the separate Plan change.

## Validation Strategy

Run bootstrap sync checks and scripts/validate. Seed disposable repositories
with the v0.7.0 CLI, inspect previews, refresh twice and compare with clean
installs. Repeat affected checks and agent trials on the combined pack.

## Closeout

- Archived At: 2026-12-26T23:19:43+08:00
- Revision: 1
- Validation: Both layouts refreshed from v0.7.0 to match new installs.
  Previews left files intact. A second refresh made no changes. Six fresh
  agents chose the expected actions for delegated and missing authority,
  changed evidence and two interruptions. Repository tests, Go vet and
  both generated artifact checks passed.
- Review: Independent full review passed without findings. The reviewer
  reproduced refresh, repair and merge bookkeeping through idle.
- Delivered: Execute covers authorized merge and recovery. Both layouts
  now install four skills. The shared regression checks both retired
  packages and preserves user-owned skills with the same names.
- Not Delivered: Agent trials used decision snapshots. No CLI change,
  release or downstream installation.
- Follow-Up Issues: NONE
