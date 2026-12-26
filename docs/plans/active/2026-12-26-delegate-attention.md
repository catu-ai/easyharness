---
template_version: 0.3.0
created_at: "2026-12-26T21:29:34+08:00"
approved_at: "2026-12-26T21:29:34+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Keep delegated work quiet and narrow the easyharness backlog

## Goal

A user returning after a break can understand the outcome from the last
reply. Routine progress stays with the worker. Keep the open backlog about
problems that still matter for a thin CLI.

### Decisions and Constraints

- The user delegated this round to the controller, including backlog
  closures. Preserve the existing approval and independent review rules.
- Shorten the instructions. Reuse the existing skills and handoff channels.

## Scope

### In Scope

- Managed guidance and its generated copies, the two maintainer triage
  skills, and a review of all open easyharness issues and prior decisions.
- Replay the two recent repository upgrades using local evidence.

### Out of Scope

- CLI changes, new workflow mechanics, releases and downstream repo edits.
  Keep private conversations and test inputs out of tracked files and GitHub.

## Acceptance Criteria

- [x] Routine test milestones stay out of user updates. A material discovery
  reaches the decision owner. Both worker handoff and final delivery explain
  the change, consequence and remaining action without prior chat.
- [x] Neither the managed block nor the distributed skill pack grows.
  Both local triage guides shrink while keeping authority and rationale clear.
- [x] Each open issue is assessed against current behavior and use.
  Changed decisions have reasons and confirmed remote state.

## Review Focus

- Can filtering hide a real blocker or leave a bare merge receipt?
  Can a valid defect be lost along with a speculative feature?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Focus communication on decisions and results

- Done: [x]
- Outcome: Short, self-contained handoffs survive both case replays.
- Covers: Criteria 1 and 2

### Step 2: Retire obsolete backlog scope

- Done: [x]
- Outcome: The open issues reflect concrete needs and explicit decisions.
- Covers: Criterion 3

## Validation Strategy

Compare original and revised responses to the same two sets of observations,
including a changed scope, routine test progress, missing authority and
post-merge follow-up. Check distribution sizes, generated assets, skill
structure and repository tests. Verify reasons, labels and closure state
against the live issue list.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
