---
name: harness-land
description: Merge with explicit authorization or resume bookkeeping after a confirmed merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Land

At `execution/finalize/await_merge`, verify the separate human merge
authorization. If the user delegated the decision, review the PR and state
your judgment. Check PR identity, current CI, sync and mergeability.
Resolve drift before merging. Return to `harness-execute` if the candidate needs repair.

Merge using the agreed repository strategy. Immediately record the actual
merge with `harness land --pr <url> [--commit <sha>]` before cleanup or
checkout changes. On resume after a merge, verify the forge record and
continue outstanding bookkeeping without merging twice.

Leave a durable update only where material context or unfinished work needs
it. Close only fully resolved issues. Finish authorized cleanup and sync,
then run `harness land complete`. Confirm idle status and landed context.
Check whether users benefit immediately or still need a release, upgrade
or deployment. Carry out authorized next steps. Report what is live, what
remains and any impact on existing users.
