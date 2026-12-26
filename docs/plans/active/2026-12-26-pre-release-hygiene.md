---
template_version: 0.3.0
created_at: "2026-12-26T20:12:47+08:00"
approved_at: "2026-12-26T20:12:47+08:00"
source_type: direct_request
source_refs: []
size: M
---

# Polish the chat workflow and Go CLI for release

## Goal

Agents can deliver a result the user can act on after time away. Keep the
instructions lean and accurate for Codex and Claude Code, and the Go CLI easy
to maintain after removal of the browser interface.

### Decisions and Constraints

- The user delegated planning, review, merge and release decisions to the
  controller. Keep independent review and respect the exact grant.
- Use current official guidance and observed behavior. Keep the shared
  workflow independent of model names. Explain material effects in chat.
- Release the chat workflow and CLI simplification as v0.7.0. Keep the
  separate goal-oriented profile deferred without promising a version.

## Scope

### In Scope

- Audit managed instructions, skills, examples, references and installation.
  Fix misleading or redundant guidance and test handling of consequences.
- Sweep dependencies, Go code, tests, scripts, CI and active documentation
  for concrete cleanup opportunities. Align current release scope.

### Out of Scope

- Redesigning state or approval mechanics, implementing new workflow profiles,
  editing historical plans, changing downstream repositories or deleting user data.
  The version bump and publication belong to the following release PR.

## Acceptance Criteria

- [ ] Installed guidance fits both agent layouts and the actual commands.
      A delegated agent distinguishes remaining user impact from routine
      bookkeeping and respects limits without unnecessary interruptions.
- [ ] Demonstrably stale code, dependency declarations and release promises
      identified in the sweep are addressed without weakening CLI guarantees.
      Generated artifacts and release checks pass.

## Review Focus

- Can the handoff omit an upgrade or a leftover side effect, ask twice for
  authority, invent approval or promise a feature the binary lacks?
- Check preserved workflow behavior, especially any removed code, generated
  assets, consumer install paths and release tooling.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Tighten the instructions and check real outcomes

- Done: [ ]
- Outcome: The managed agreement and skills steer accurate, concise delivery.
- Covers: Criterion 1
- Check: Exercise installed assets, ordinary tasks and a delegated upgrade.

### Step 2: Clean up and validate the release scope

- Done: [ ]
- Outcome: The Go build, active documentation and release scope agree.
- Covers: Criterion 2
- Check: Verify module metadata, build, tests and release readiness.

## Validation Strategy

- Run bootstrap and schema sync checks, Go module and static checks,
  targeted regressions and scripts/validate-release. Compare installs and
  representative agent responses in disposable workspaces.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
