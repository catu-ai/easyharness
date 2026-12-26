---
name: harness-execute
description: Implement and publish an approved plan, merge with separate authorization or resume after a merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Execute

Run `harness status` and read the root plan. Resume at the current node
without routine prompts. At `plan`, run `harness execute start` only with
approval or return to `harness-plan`. At `await_merge` or `land`, go to
[Merge and recovery](#merge-and-recovery).

For coordinated work use `harness status --plan <id-or-path>`. Respect
dependencies, complete each child's steps and Result, and run the lifecycle
only on the root.

Check behavior against the request and corrections. Resolve reversible
choices within scope. Flag consequential deviations early. Get approval
before material changes and continue independent work meanwhile.

Test success and failure paths with the repository's checks. Tie evidence
to the tested candidate and recheck affected behavior after edits. Mark
completed steps and acceptance criteria, then commit the candidate.

1. Obtain [independent review](references/review-orchestration.md).
2. [Close out and archive](references/closeout-and-archive.md).
3. [Publish and check evidence](references/publish-ci-sync.md).

## Merge and recovery

At `execution/finalize/await_merge` or `land`, verify the recorded PR,
target branch and reviewed candidate on the forge.

- **Open PR.** Recheck CI, sync and mergeability. Resolve drift and renew
  testing and review if the candidate changes. Without separate merge
  authority, send the decision owner the PR link and recommendation,
  then wait. For a delegated decision, review the PR and state your
  judgment. Merge only with approval using the agreed strategy.
- **Merged but unrecorded.** Record the confirmed merge immediately
  with `harness land --pr <url> [--commit <sha>]` before cleanup, sync
  or checkout changes. Never merge again.
- **In `land`.** The merge is recorded. Finish authorized cleanup and
  sync. Post only material follow-up and close only resolved issues.
  Run `harness land complete` and confirm `idle` with landed context.
  Complete any authorized rollout.

## Handoff

Assume the reader sees only this reply. Show the before and after, even
if blocked. Say what users can do and how. Distinguish merged, released
and deployed. Explain consequential deviations, your judgment, uncertainty
that could change it and what remains. Check what took effect. A CLI
upgrade can leave old skills installed.

Workers follow the outcome with a recommendation and evidence links for
the controller. Controllers explain the combined effect and tradeoffs once.
Name both approaches. Verify the baseline, distinguishing historical,
rerun and matched results. Use `harness-explain` for harder comparisons.
