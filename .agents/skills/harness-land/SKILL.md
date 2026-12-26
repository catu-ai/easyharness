---
name: harness-land
description: Merge an explicitly approved candidate and finish post-merge bookkeeping. Use only with human merge approval.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Land

At `execution/finalize/await_merge`, verify explicit merge approval, PR
identity, current CI, sync and mergeability. Resolve drift before merging.
Return to `harness-execute` if the candidate needs repair.

Merge using the agreed repository strategy. Immediately record the actual
merge with `harness land --pr <url> [--commit <sha>]` before cleanup or
checkout changes. On resume after a merge, verify the forge record and
continue outstanding bookkeeping without merging twice.

Leave a durable update only where material context or unfinished work needs
it. Close only fully resolved issues. Finish authorized cleanup and sync,
then run `harness land complete`. Confirm idle status and landed context.
Tell the user what landed, where and what remains. Distinguish a merge from
a release or deployment.
