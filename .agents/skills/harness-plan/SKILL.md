---
name: harness-plan
description: Propose or revise a tracked plan and explain the decision in chat before seeking explicit human approval. Includes coordinated subplans.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Plan

Use `harness status` and `harness plan template`. Record enough for a future
agent to understand the problem, agreed choices, constraints, exclusions
and why they matter. Distinguish assumptions from user decisions. Describe
observable outcomes, the fewest useful steps and how to test them. Put the
case most likely to expose a wrong interpretation in Review Focus.

Use the ordinary template by default. Ask about splitting an XXL proposal.
Use `--lightweight` only with explicit approval for one low-risk XXS change.
Use `--coordinated` for one candidate needing parallel agent-owned subplans.
Create flat children with `--subplan` in `supplements/<root-stem>/subplans/`.
Only the root owns approval and the candidate lifecycle, in every profile.

Keep review, archive, publish and land out of implementation steps. Name
deferred work. Reserve supplements for bulky durable context. Run
`harness plan lint <plan-path>`.

In chat, show what will change, what stays the same and any surprising
default or cost. Use a concrete example where interpretations differ. Ask
for approval of that outcome without requiring the user to open the plan.
Resolve material disagreements first. After explicit human approval record
`harness plan approve --by human` on the agreed root. Return for steering
if the goal, scope, constraints, acceptance or authority materially change.
