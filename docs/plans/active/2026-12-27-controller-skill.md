---
template_version: 0.3.0
created_at: "2026-12-27T11:34:25+08:00"
approved_at: "2026-12-27T11:34:47+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Delegate attention with a small controller skill

## Goal

Let one controller own independent outcomes through delivery. A short request
should suffice without the user relaying decisions or piecing together results.

### Decisions and Constraints

- The user delegated this implementation and merge. Keep plan and merge authority distinct.
- Prefer resumable Codex threads or Claude Code App sessions for independent work.
  Keep bounded help available and simple tasks direct.
- Pay for the skill by removing repetition across the installed instructions.

## Scope

### In Scope

- Managed guidance, mirrored assets, installation checks, usage and a paired Codex trial.

### Out of Scope

- CLI changes, Claude Code App trials, releases and downstream refreshes.

## Acceptance Criteria

- [x] The pack installs the controller and retains review, approval and recovery boundaries with fewer total instruction words and lines than v0.8.0.
- [ ] Fresh Codex threads run the same short request on both packs. Record delegation, attention cost, combined correctness, evidence usability and limits.

## Review Focus

- Can two individually valid worker answers lead to a wrong combined decision?
  Check that suppressing routine chatter still leaves real user decisions visible.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Route independent work to a controller

- Done: [x]
- Outcome: Short briefs, durable owners, delegated decisions and one combined handoff fit the existing budget.
- Covers: Installed guidance and authority boundaries.
- Check: Compare the whole pack, run sync and installation tests and repo validation.

### Step 2: Compare actual thread behavior

- Done: [ ]
- Outcome: A paired run distinguishes observed behavior from claims about general reliability.
- Covers: Short request, worker briefs, attention and usable results.
- Check: Inspect actual thread messages, independent assignments, local evidence and conclusions against fixed inputs.

## Validation Strategy

- Exercise both installation layouts and a repeat refresh. Compare with v0.8.0.
- Use isolated local analysis with no real trial PRs. Count visible updates separately from
  requests for user intervention. Measure actual worker briefs, check links after handoff
  and note any platform limits or confounds.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
