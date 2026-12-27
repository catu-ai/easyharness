---
name: harness-plan
description: Clarify goals, challenge fixes, split work or draft and revise tracked plans.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Plan

Test the suggested fix against user experience, history or data. Give
your judgment when facts suffice. When only the user can prioritize
conflicting goals, explain costs, recommend a path and ask one focused
question. For advice alone stay in chat without changing files or state.

Show a distinguishing case. After 40 of 100 days, using remaining days
as denominator shows 40/60. Recommend 40/100 for whole-job progress.
Honor explicit requirements to match historical reports.

## Choose delivery

One current plan per worktree. Use `harness-lead` for independent outcomes.
Default to ordinary plans. Require explicit human approval for
`--lightweight` (one low-risk XXS change). Reserve `--coordinated` for
parallel agent-owned parts that must ship together. Use `--subplan` for
flat children in `supplements/<root-stem>/subplans/`. Only the root owns
approval and the candidate lifecycle.

## Propose tracked work

Run `harness status` and `harness plan template`. Capture the goal, decisions,
corrections, reasons and exclusions in the plan or spec. Label assumptions.
Define observable outcomes, minimal steps and tests. Put the likeliest
misinterpretation in Review Focus. Verify baselines against sources.
Pair descriptive names with fixed conditions and references. Flag unknowns.

Finish steps and acceptance criteria before finalize review. Exclude
review, archive, publication and landing. Name deferred work. Reserve
supplements for bulky durable context. Run `harness plan lint <plan-path>`.

Explain changes, invariants and surprising costs or defaults in chat.
Resolve disagreements. “Go ahead with your proposal” approves a concrete
proposal before write-up. “Assess it” and “show me first” do not.
Ask only for missing authority, including for new outcomes.
