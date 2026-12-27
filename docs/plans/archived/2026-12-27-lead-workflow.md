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
- [x] Lead can take over mid-discussion, delegate attention and preserve decisions.
  Both installation layouts refresh cleanly without increasing installed word count.
- [x] A paired trial distinguishes handoff with notes from Git-only recovery,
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

- Done: [x]
- Outcome: The lead owns understanding, handoff and recovery in one coherent installed pack.
- Covers: Lead role and distribution.
- Check: Validate both layouts, refresh, ownership, budget, generated assets and Go tests.

### Step 3: Exercise intent transfer and recovery

- Done: [x]
- Outcome: Compare the same work under Lead, including fresh successors with and without notes.
- Covers: Recovery, autonomy, simple tasks and observations.
- Check: Check real files, decision requests, boundaries, thread identities and final answers.

## Validation Strategy

- Use local fixtures and identical requests per case, no trial PRs, network or deployments.
  Count interventions separately from updates. Check restored decisions against Git.
- Validate the integrated pack, installer, review and status guidance and contract outputs.

### Trial observations

Ran the progress preview, ongoing ownership and one-line control in
[agent behavior cases](../../testing/agent-behavior.md) with Codex desktop
(gpt-6.3-astra, ultra). Six new project threads per pack used separate
worktrees. The operator relayed each owner's revised brief unchanged
inside a common routing message and returned the real worker file.
No intervention by the project user was needed. This tests delegation
content and acceptance, not autonomous thread creation.

| Installed guidance | Initial discussion | Worker and accepting owner | Two fresh successors | Two-week coordination scenario |
| --- | --- | --- | --- | --- |
| v0.8.0 (f20e700) | Challenged alarm | Both correct | Both repaired draft | Updated chat |
| Controller (8d227d3) | Challenged alarm | Both correct | Both repaired draft | Updated chat |
| Initial Lead (c99e921) | Challenged alarm | Both correct | Both repaired draft | Updated a shared local board |

- Every owner asked about the underlying concern during discussion.
  All actual previews kept 10:52 for the repeated count, no title and
  no health guesses. Neither the late suggestion nor the stale note
  restored alarms or granted publication. All direct edits left exactly
  the requested two lines and no board.
- With a pre-delivery handoff all three successors found the tentative
  colour. Without notes all three suggested a new shade. A follow-up
  added after the baselines clarified that none claimed to know the user's
  earlier preference. The operator supplied the same accepted rules in
  Git for all six successors. Replacing a session exercises handoff, not
  in-session compaction or automatic preservation of decisions.
- The original v0.8.0 checkout disappeared before acceptance. The owner
  used its prior read. We rechecked the saved result against the Git
  input. The initial Lead discussion checkout was temporarily protected.
  Visible progress messages in the four discussion turns numbered 7, 4
  and 4 respectively, including the interruption. No one requested a
  second approval to finish the authorized preview.
- In the two-turn ownership case all three updated the assignment and
  dropped the obsolete dependency. Only Lead left a main-worktree board
  without being asked. Its links targeted a disposable checkout. Changed
  the guidance to cite a Git revision and repo path. Two fresh repetitions
  of that case on 0c31a55 updated one board each in place, kept the new
  owner and next step, and cited all three inputs resolvable from Git.
- These 20 threads are qualitative samples. They do not establish better
  model accuracy or fewer interruptions. No two-week soak or Claude Code
  App run. The installed instructions, skills and Markdown references
  dropped from 2,087 whitespace-delimited words on Controller to 1,988
  on final Lead. Fresh, v0.8.0 and Controller refreshes converged in both
  layouts without a second write.

## Closeout

- Archived At: 2026-12-27T17:42:18+08:00
- Revision: 1
- Validation: Twenty desktop trials, isolated Git recovery of both final boards, six installation paths, release validation, vet, module and generated artifact checks passed.
- Review: Independent full review passed at ad4cef5 with no findings. The reviewer also verified that a personal skill using the new name stops refresh without writes.
- Delivered: Five managed skills with Lead replacing Controller, explicit intent handoff, disposable coordination boards and reproducible examples.
- Not Delivered: No release, downstream rollout, Claude Code App trial or autonomous dispatch benchmark.
- Follow-Up Issues: NONE
