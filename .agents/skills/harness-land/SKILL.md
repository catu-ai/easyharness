---
name: harness-land
description: Merge with explicit authorization or resume bookkeeping after a confirmed merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Land

At `execution/finalize/await_merge`, verify separate merge authorization.
For a delegated decision review the PR and state your judgment. Verify PR
identity, CI, sync and mergeability. Resolve drift. Return to
`harness-execute` for repairs.

Merge using the agreed strategy. Immediately record the actual merge with
`harness land --pr <url> [--commit <sha>]` before cleanup or checkout changes.
On resume verify the forge record and finish bookkeeping without merging twice.

Post only material follow-up. Close only resolved issues. Finish authorized
cleanup and sync. Run `harness land complete` and confirm idle status with
landed context. Complete any authorized rollout.

Even in a one-line worker reply, describe what users can do and how,
in words they understand without the feature name. Distinguish merged,
released and deployed. State any remaining action.
