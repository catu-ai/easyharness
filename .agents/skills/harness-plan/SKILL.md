---
name: harness-plan
description: Clarify goals, evaluate fixes, split work or propose and revise a tracked plan. Use harness-execute for approved work.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Plan

## Understand the goal

Test the proposed fix and your interpretation against user experience,
repo history or data. Give your judgment when facts suffice. When only
the user can prioritize conflicting goals, explain costs, recommend a
path and ask one focused question. For advice alone stay in chat without
changing files or workflow state.

Show a distinguishing case. Resuming after 40 of 100 days, using remaining
days as the total shows 40/60. Recommend 40/100 for whole-job progress.
Honor explicit requirements to match historical reports.

## Choose how to deliver

One current plan per worktree. Use `harness-controller` for independent
deliveries. Default to ordinary plans. Require explicit human approval
for `--lightweight` (one low-risk XXS change). Reserve `--coordinated` for
parallel agent-owned parts that must ship together. Use `--subplan` for
flat children in `supplements/<root-stem>/subplans/`. Only the root owns
approval and the candidate lifecycle.

## Propose tracked work

Run `harness status` and `harness plan template`. Capture the problem,
decisions, reasons, constraints and exclusions. Label assumptions. Describe
observable outcomes, minimal steps and tests. Put the likeliest way to
misread the request in Review Focus.

Recover baselines from source. Pair descriptive names with fixed conditions
and exact references. Flag unknowns instead of guessing from IDs.

Steps and acceptance criteria must finish before finalize review. Exclude
review, archive, publication and landing. Name deferred work. Reserve
supplements for bulky durable context. Run `harness plan lint <plan-path>`.

In chat explain what changes, what stays and surprising defaults or costs.
Resolve material disagreements. “Go ahead with your proposal” approves a
concrete proposal even before write-up. “Assess it” and “show me first”
do not. Ask only for missing authority, including for new outcomes.
