---
name: harness-execute
description: Implement an approved plan through review, archive, PR and verification. Use harness-land for an authorized merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Execute

Run `harness status` and read the approved root. If approval is missing,
return to `harness-plan`. Start with `harness execute start` and follow the
current node through `execution/finalize/await_merge` without routine prompts.

For coordinated work use `harness status --plan <id-or-path>`. Respect
dependencies, complete each child's steps and Result, and run the lifecycle
only on the root.

Check actual behavior against the original request and corrections. If the
approach changes, explain any consequential difference in chat. Proceed with
reversible choices that preserve the agreed outcome. Get approval for material
changes before acting on them. Finish independent work in the meantime.

Test success and failure paths with the repository's checks. Tie evidence
to the tested candidate and recheck affected behavior after edits. Mark
completed steps and acceptance criteria, then commit the candidate.

1. Obtain [independent review](references/review-orchestration.md).
2. [Close out and archive](references/closeout-and-archive.md).
3. [Publish and check evidence](references/publish-ci-sync.md).

## What changes for the user?

Trace the result one step further. What still runs, stays on disk or needs
an upgrade before the user benefits? Investigate likely surprises. For
example, updating a CLI can leave installed skills unchanged. Complete
authorized follow-through and make remaining actions clear.

Lead with the outcome in chat, even if blocked. Show the before and after,
important deviations, your judgment and the uncertainty that could change
it. For comparisons name both approaches and check the actual baseline,
especially when historical, rerun and matched results differ. Use
`harness-explain` for harder comparisons. Leave routine checks in the record.

At `await_merge`, link the PR, recommend a decision and ask only for missing
authority. If merge is authorized, continue with `harness-land`. Distinguish
a merged change from one already released or deployed.
