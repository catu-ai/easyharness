---
template_version: 0.3.0
created_at: "2026-12-26T23:00:48+08:00"
approved_at: "2026-12-26T23:01:19+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Fold discovery into planning and split independent deliveries

## Goal

Let an agent answer a question, challenge a proposed fix or develop a
tracked proposal in one conversation. Let the controller split delivery
by what the user can accept and merge independently.

### Decisions and Constraints

- Keep discussion in chat until tracked work is warranted. Check the
  user's idea and the agent's interpretation against available evidence.
  Recommend a path. Ask only about consequential choices the user owns.
- Handle simple work directly. Honor requests for visible threads.
  Reserve coordinated subplans for parallel work that must ship together.
- Keep delegated authority, separate plan and merge decisions, independent
  review and the other four skills, including Land.

## Scope

### In Scope

- Managed agreement and Plan, removal of Discovery, generated copies,
  workflow prompts that still direct users to discovery, docs and tests.
- Exercise the standard refresh from v0.7.0 in both repository layouts.

### Out of Scope

- Changes to the Execute lifecycle, other CLI cleanup, releases and
  downstream edits. No compatibility alias or new approval gate.

## Acceptance Criteria

- [x] Fresh agents can finish a discussion without creating a plan, use
  evidence to challenge an assumption, and isolate a real user decision.
- [x] Agents distinguish direct work, separate plans and PRs in requested
  visible threads, and a single inseparable coordinated candidate.
- [x] Fresh and refreshed Codex and Claude installs have Plan, Execute,
  Reviewer, Land and Explain. Refresh preserves user content, removes
  managed Discovery and is repeatable. Active guidance and tests agree.

## Review Focus

- Would advice alone start tracked work? Would a request for parallel
  threads collapse independently mergeable changes into one PR?
- Can stale instructions or a sixth managed skill survive an upgrade?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Give Plan the conversation and delivery decisions

- Done: [x]
- Outcome: Update managed sources, sync outputs and align docs and idle
  guidance. Exercise the choices with fresh agents.
- Covers: Criteria 1 and 2
- Check: Compare replies and proposed actions against the scenarios above.

### Step 2: Verify the five-skill pack

- Done: [x]
- Outcome: Exercise live skill names in existing tests and cover removal
  of an obsolete managed package while retaining user-owned files.
- Covers: Criterion 3
- Check: Test previews, install, refresh and a second run in both layouts.

## Validation Strategy

Use fresh agents on realistic prompts without giving them the expected
answers. Build the tagged v0.7.0 CLI locally, seed disposable repositories
and rerun the original init commands with the new binary. Check outputs,
bootstrap sync, repository validation and Go vet.

## Closeout

- Archived At: 2026-12-26T23:14:38+08:00
- Revision: 2
- Validation: In writable trials the reader comparison got a direct answer. Both digest replies asked about timeliness versus completeness after the revision, compared with neither in two earlier trials here. Files, branches and workflow state stayed unchanged. Codex and Claude refreshes from v0.7.0 matched clean installs and repeated without changes. Previews, bootstrap sync, scripts/validate-release and go vet passed.
- Review: Independent full and linked delta reviews passed with no findings. The reviewer repeated both upgrades.
- Delivered: Plan covers advice and proposals. Agents recommend a path and leave conflicting priorities to the user. Independent changes get separate worktrees, plans and PRs. Five managed skills remain, including Land.
- Not Delivered: The small trial cannot establish general reliability. No desktop UI test, release or downstream refresh. Move personal files out of managed packages before refreshing.
- Follow-Up Issues: NONE
