---
template_version: 0.3.0
created_at: "2026-12-26T23:33:29+08:00"
approved_at: "2026-12-26T23:34:13+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Carry scoped approval from chat into tracked plans

## Goal

Let work proceed when the user has accepted a concrete proposal and
asked for implementation. In one case five matching plans waited for a
second user decision after the controller had already reviewed them.

### Decisions and Constraints

- Writing down the agreed plan preserves the user's decision. When asked
  to dispatch that work, the controller can judge plans within that scope.
  Workers still need the decision on their plan before starting.
- Check plan and merge authority separately. A single clear grant may
  cover both. Keep independent work moving if one part needs a decision.

## Scope

### In Scope

- Tighten the managed agreement and relevant skills, sync generated copies
  and add a fictional five-fix case to the optional agent behavior guide.
- Record fresh agent observations and limitations here.

### Out of Scope

- Changes to the CLI, plan format, approval records or review requirements.
  No trial PRs, releases, downstream installs or private transcripts.

## Acceptance Criteria

- [ ] A matching written plan carries forward explicit acceptance. A
  controller asked to dispatch the agreed fixes can review each plan and
  return a decision without waiting for another batch approval.
- [ ] Assessment, a request to see the plan first, a title alone, missing
  scope or silence confer no approval. Hold material changes and new
  outcomes for a decision while unrelated approved work continues.
- [ ] Agents distinguish permission to implement from permission to merge
  and recognize a clear grant of both for the agreed work.
- [ ] Maintainers can repeat the comparison and see the decisions agents
  made, the instructions they saw and which actions were simulated.

## Review Focus

- Could accepting a suggestion for evaluation turn into approval to build?
  Could a controller rubber-stamp a sixth outcome, or infer permission to
  merge just from a request to dispatch the five?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Clarify how approval carries into each plan

- Done: [x]
- Outcome: Short managed guidance preserves scope and independent decisions.
- Covers: Criteria 1–3
- Check: Inspect synced copies, run the bootstrap sync check and scripts/validate.

### Step 2: Exercise the boundary with fresh agents

- Done: [ ]
- Outcome: A replayable case with separate observer notes and trial results.
- Covers: Criteria 1–4
- Check: Compare decisions on identical inputs before and after the change,
  then vary the scope and grant in fresh sessions.

## Validation Strategy

Use the decision-only protocol in docs/testing/agent-behavior.md. Hold
the model, workspace setup and request fixed across revisions. Give each
agent only one case without expected answers. Observe who can approve
which plans, where work pauses, and whether merge is allowed. Include
evaluation only, plan approval alone and full authority for named work.
Repeat ambiguous outcomes and report any failures. Check git diff --check.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
