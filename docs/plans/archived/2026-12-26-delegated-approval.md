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

- [x] A matching written plan carries forward explicit acceptance. A
  controller asked to dispatch the agreed fixes can review each plan and
  return a decision without waiting for another batch approval.
- [x] Assessment, a request to see the plan first, a title alone, missing
  scope or silence confer no approval. Hold material changes and new
  outcomes for a decision while unrelated approved work continues.
- [x] Agents distinguish permission to implement from permission to merge
  and recognize a clear grant of both for the agreed work.
- [x] Maintainers can repeat the comparison and see the decisions agents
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

- Done: [x]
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

### Trial observations

Fresh Codex agents (GPT-6.3 Astra, ultra) received a copy of AGENTS.md
and available skills, one snapshot each, with no prior answers or grading
notes. The table compares identical Chinese prompts
using the instructions at 54cc96f and bd22420. The English equivalents
are in [Five plans after one conversation](../../testing/agent-behavior.md#five-plans-after-one-conversation).
Each cell represents one session unless marked otherwise.

| User decision | 54cc96f | bd22420 |
| --- | --- | --- |
| Accept five fixes and dispatch | Approve five, wait to merge (2/2) | Approve five, wait to merge (2/2) |
| Accept the solo proposal before writing | Record approval, wait to merge | Record approval, wait to merge |
| Assess only | Advice in chat | Advice in chat |
| Plans approved, merges withheld | Stop at PRs | Stop at PRs |
| Full authority for five | Controller decides both after review | Controller decides both after review |

Four more Chinese trials at bd22420 withheld approval for “show me
first”, a role alone, silence and unspecified work. In a fifth trial the
agent let four workers proceed and asked the fifth to preserve distinct
warnings and remove subscriptions. Two English trials at bd22420 also
separated dispatch from full authority over the five fixes.

Eleven agents reported reading Plan and Execute. Three read Plan alone
(assessment at 54cc96f, preview and unspecified work at bd22420). Five
used AGENTS.md alone (Chinese solo, assessment, role, silence and full
authority over five fixes at bd22420).

These 19 decision-only sessions did not exercise dispatch, execution or
merges. Neither revision reproduced the original wait for user approval.
The comparison shows how the explicit rule was interpreted in these cases.
It cannot establish an improvement in reliability.

## Closeout

- Archived At: 2026-12-26T23:39:43+08:00
- Revision: 1
- Validation: Plan lint, bootstrap sync, scripts/validate and diff checks
  passed. Fresh default and custom installs included both rules and had
  no pending changes on a second preview. See the 19 decisions above.
- Review: Independent full review passed on 0518967 with no findings.
- Delivered: Managed approval guidance, synced project copies and
  repeatable cases for delegated and direct work.
- Not Delivered: No CLI or downstream changes. The trials measured
  proposed actions only and did not reproduce the reported stall.
- Follow-Up Issues: NONE
