---
template_version: 0.3.0
created_at: "2026-12-26T23:33:37+08:00"
approved_at: "2026-12-26T23:34:26+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Check published review coverage before merge handoff

## Goal

Give a controller the same answer about review coverage before and after
a PR merges. A clean checkout can still be behind an unreviewed remote
change. Green checks alone cannot establish that the change was reviewed.

### Decisions and Constraints

- Reuse the published candidate check from `land`, including its base-aware
  comparison and manual fallback. Keep the separate local worktree safeguards.
- Let recorded evidence drive the workflow node. Live PR observations can
  suppress merge advice and request a refresh without writing any state.
- Keep manual checks usable when the provider has no hosted checks.

## Scope

### In Scope

- Archived handoff status, its guidance and shared review coverage checks.
- Regression tests with real Git commits and simulated provider responses.

### Out of Scope

- New evidence formats, test-tree attestation, managed instructions, changes
  to merge authority, forge writes by the CLI, or changes to plan rendering.

## Acceptance Criteria

- [x] An unreviewed remote change blocks handoff after refresh even on the
  original reviewed checkout. Status and land identify the same change.
- [x] A different PR cannot reuse fresh sync evidence from the old PR.
  A known head or base change prompts evidence repair before review or merge
  advice. Status stays read-only.
- [x] Syncing unrelated upstream changes preserves review after refresh.
  Overlap or changed product content still requires review. Manual checks
  and recovery after a merged PR remain usable.

## Review Focus

- Hold local HEAD and successful checks fixed. Advance only the PR head,
  then compare advice before and after refresh. Contrast that with a clean
  base sync where the candidate's own changes are identical.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Check the recorded PR before recommending merge

- Done: [x]
- Outcome: Use the same published coverage decision as land and distinguish
  a wrong PR or unavailable evidence from a proven change.
- Covers: Criteria 1 and 2.
- Check: Exercise a second checkout's extra file and replacement PR against
  both status and land.

### Step 2: Guide stale observations to the right next action

- Done: [x]
- Outcome: Detect outdated identities even when check statuses match.
  Keep the existing recovery path for already merged PRs.
- Covers: Criteria 2 and 3.
- Check: Compare observations across refresh for unrelated sync, overlap
  and missing hosted checks. Check that status leaves recorded evidence intact.

## Validation Strategy

- Run focused status and lifecycle tests, built CLI handoff scenarios,
  `go test ./...`, `go vet ./...` and `git diff --check`.

## Closeout

- Archived At: 2026-12-26T23:44:27+08:00
- Revision: 1
- Validation: Six built CLI scenarios used real Git commits and simulated
  GitHub responses. The integrated candidate passed `go test -count=1 ./...`,
  `go vet ./...` and `git diff --check`. Focused race tests passed on the
  original candidate.
- Review: Independent full review passed at `b0468fb`. A linked delta review
  passed at `c01659f` after integrating main through `1415998`. No findings.
- Delivered: Status checks the same recorded PR as land, distinguishes
  stale evidence and missing commits from changes requiring review, and
  preserves manual checks, local edit safeguards and merged PR recovery.
- Not Delivered: None.
- Follow-Up Issues: NONE
