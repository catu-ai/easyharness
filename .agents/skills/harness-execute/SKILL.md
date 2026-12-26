---
name: harness-execute
description: Carry out an approved plan directly or with workers, obtain independent review, archive, publish and explain the result before merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Execute

Run `harness status`, read the approved root and follow the current node.
If approval is missing, return to `harness-plan`. Use `harness execute start`
once approved. Work through `execution/finalize/await_merge` without routine
confirmation. Only `harness-land` handles an explicitly approved merge.

## Deliver the outcome

Work directly or delegate independent pieces as useful. Give each worker
the original problem, corrections, limits, ownership and where to report.
Keep shared edits and integration with the controller. For coordinated work
use `harness status --plan <id-or-path>`. Respect dependencies, complete each
child's steps and Result, and run the lifecycle only on the root.

Check actual behavior against the user's goal as well as the plan. When
evidence changes your approach, show a consequential difference in chat as
soon as it matters. Within scope choose a reversible path that preserves the
result and keep going. If a choice would change the agreed outcome or exceed
authority, hold that action, finish independent work and bring back a concrete
recommendation. Get explicit approval for a material plan change before
acting on it. Silence never settles an open decision.

Test the relevant success and failure cases. Use the repository's checks,
including local suites. Preserve which candidate was tested, recheck changes
and distinguish missing coverage from a pass. Mark completed steps and
acceptance criteria, then commit the candidate.

## Finish

1. Obtain [independent review](references/review-orchestration.md).
2. [Close out and archive](references/closeout-and-archive.md).
3. [Publish and check evidence](references/publish-ci-sync.md).

Investigate the uncertainty most likely to change your judgment. In chat
lead with the outcome even if blocked. Show the before and after, any material
departure from what the user expected and why. Surface remaining uncertainty
and consequences they might miss. Give your assessment, including what you'd
do differently when useful. Keep routine checks in the record. Use
`harness-explain` for harder comparisons.

When returning with results, briefly reintroduce both approaches and the
decisive difference. Check which baseline the numbers actually use. Distinguish
a historical result, a rerun and a matched comparison when they differ.

Distinguish what was proposed, implemented, merged or deployed. At
`await_merge`, link the PR, recommend a decision and identify any approval
still needed. The message should stand alone even if the user never opens it.
