---
template_version: 0.3.0
created_at: "2026-12-27T17:27:00+08:00"
approved_at: "2026-12-27T17:27:32+08:00"
source_type: direct_request
source_refs: []
size: M
---

# Preserve user intent across delegated work and lead changes

## Goal

A user can discuss a rough idea with one lead, change their mind, leave
and come back to a coherent result. Swapping leads must preserve what Git
establishes even if all local notes are gone.

### Decisions and Constraints

- User delegated plan approval and merge for this work. Separate those decisions.
- Replace the Controller skill with Lead. Prefer independent Codex threads or
  Claude Code App sessions. Keep simple work direct and bounded help available.
- Keep five skills. Trade repetition for guidance. No new commands, services,
  state machines or global files. No dependency from tracked work to local notes.

## Scope

### In Scope

- Compare v0.8.0, the initial five-skill pack and Lead in real Codex threads.
- Update the shared pack, live role terminology, generated assets, tests and examples.

### Out of Scope

- Claude Code App testing, downstream upgrades and production changes in trial projects.
  Evaluate release readiness separately.

## Acceptance Criteria

- [x] Independent Codex baselines cover discussion, corrections and concrete delegation.
- [ ] Lead can take over mid-discussion, delegate attention and preserve decisions.
  Both installation layouts refresh cleanly without increasing installed word count.
- [ ] A paired trial distinguishes handoff with notes from Git-only recovery,
  absence of authority and direct simple work. Record misses as well as successes.

## Review Focus

- Can a first idea or outdated note override a later correction? Can missing
  notes cause a guessed approval or prevent independent progress?
- Check routing for solo work, delegated owners, reviewers and coordinated plans.
  Inspect actual worker output and clean upgrades, including name collisions.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Establish two baselines

- Done: [x]
- Outcome: Reproducible starting cases with real desktop threads and independent workers.
- Covers: Baseline comparisons.
- Check: Record actual actions, discussion boundaries and worker deliverables.

### Step 2: Replace the managed role and tune the pack

- Done: [ ]
- Outcome: The lead owns understanding, handoff and recovery in one coherent installed pack.
- Covers: Lead role and distribution.
- Check: Validate both layouts, refresh, ownership, budget, generated assets and Go tests.

### Step 3: Exercise intent transfer and recovery

- Done: [ ]
- Outcome: Compare the same work under Lead, including fresh successors with and without notes.
- Covers: Recovery, autonomy, simple tasks and observations.
- Check: Check real files, decision requests, boundaries, thread identities and final answers.

## Validation Strategy

- Use local fixtures and identical requests per case, no trial PRs, network or deployments.
  Count interventions separately from updates. Check restored decisions against Git.
- Validate the integrated pack, installer, review and status guidance and contract outputs.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
