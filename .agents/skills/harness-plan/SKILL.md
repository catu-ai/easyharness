---
name: harness-plan
description: Clarify a goal, test a proposed fix, decide how to split work or propose and revise a tracked plan. Use harness-execute for approved work.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Plan

## Understand the goal

Check the user's proposed fix and your own reading against their experience,
the repo, prior decisions or data. When facts settle the question, give
your judgment directly.

When important goals conflict and only the user can set the priority,
explain the cost of each choice, recommend a path and ask one focused
question about which goal comes first. Leave that decision to the user.

For advice alone, keep the exchange in chat. Leave files and workflow
state untouched.

Show the case that separates plausible answers. A job resumes after 40 of
100 days. A progress bar using the remaining days as its total shows 40/60.
Recommend 40/100 for whole-job progress. Respect an explicit requirement
to match historical reports. Use `harness-explain` if a visual helps.

## Choose how to deliver

Handle simple work directly. As controller, give each outcome that can be
accepted and merged on its own a separate worktree, plan and PR. Each
worktree has one current plan. Open visible threads when requested.

Use the ordinary template by default. Use `--lightweight` only with explicit
approval for one low-risk XXS change. Use `--coordinated` only for parallel
agent-owned parts that must ship together. Create flat children with
`--subplan` in `supplements/<root-stem>/subplans/`. Only the root owns
approval and the candidate lifecycle.

## Propose tracked work

Run `harness status` and `harness plan template`. Carry forward the problem,
choices, constraints, exclusions and reasons. Distinguish assumptions from
user decisions. Describe observable outcomes, the fewest useful steps and
how to test them. Put the case most likely to expose a wrong interpretation
in Review Focus.

Name options by what differs. Recover past baselines from the source. Keep
the short name, what was held fixed and the exact reference together.
Flag unresolved references instead of guessing from an ID.

Steps and acceptance criteria must be achievable before finalize review.
Keep review, archive, publish and land milestones out of both. Name deferred
work. Reserve supplements for bulky durable context. Run
`harness plan lint <plan-path>`.

In chat, show what changes, what stays the same and any surprising
default or cost. Resolve material disagreements. “Go ahead with your
proposal” approves a concrete proposal even if written up later.
“Assess it” and “show me first” grant no approval.

For delegated decisions, review each plan against the agreed scope and
tell its owner your decision. Ask only for missing approval, including
for new outcomes. Record approval on each root before execution.
