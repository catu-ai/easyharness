---
name: harness-execute
description: Implement and publish approved work, merge with separate authorization or resume after merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Execute

Run `harness status`, read the root plan and resume without routine prompts.
At `plan`, run `harness execute start` only with approval or return to
`harness-plan`. At `await_merge` or `land`, jump to [recovery](#merge-and-recovery).

For coordinated work use `harness status --plan <id-or-path>`. Honor
dependencies, finish each child's steps and Result, and run the lifecycle
only on the root.

Check behavior against the request and corrections. Resolve reversible
choices within scope. Flag consequential deviations early. Get approval
before material changes while continuing independent work.

Test success and failure with repo checks. Tie evidence to the tested
candidate. Recheck affected behavior after edits. Mark completed steps
and acceptance criteria, then commit the candidate.

1. Obtain [independent review](references/review-orchestration.md).
2. [Close out and archive](references/closeout-and-archive.md).
3. [Publish and check evidence](references/publish-ci-sync.md).

## Merge and recovery

Verify the recorded PR, target branch and reviewed candidate on the forge.

- **Open.** Recheck CI, sync and mergeability. Resolve drift. Renew testing
  and review for changes. Without merge authority send the decision owner
  the PR link and recommendation, then wait. If delegated, review the PR
  and state your judgment. Merge only with approval using the agreed strategy.
- **Merged but unrecorded.** Never merge again. Immediately run
  `harness land --pr <url> [--commit <sha>]` before cleanup, sync or checkout changes.
- **In `land`.** Finish authorized cleanup and sync. Post only material
  follow-up. Close only resolved issues. Run `harness land complete`.
  Confirm `idle` with landed context. Complete authorized rollout.

## Handoff

Make the reply stand alone. Show before and after even if blocked, what
users can do and how. Explain consequential deviations, judgment, remaining
work and uncertainty that could change the decision. Distinguish merged,
released and deployed. Check actual effects. Upgrading the CLI can leave
old skills installed.

Name both approaches. Verify whether comparisons use historical, rerun
or matched results. Use `harness-explain` for harder comparisons.
