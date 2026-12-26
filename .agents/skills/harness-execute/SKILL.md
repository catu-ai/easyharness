---
name: harness-execute
description: Implement an approved plan through review, archive, PR and verification. Use harness-land for an authorized merge.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Execute

Run `harness status` and read the approved root. Return to `harness-plan`
if approval is missing. Run `harness execute start` and follow the current
node through `execution/finalize/await_merge` without routine prompts.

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

## Handoff

Assume the reader returns tomorrow and sees only this reply. Show the
before and after, even if blocked. Explain consequential deviations, your
judgment, uncertainty that could change it and what remains. Check what
took effect. A CLI upgrade can leave old skills installed.

Workers follow the outcome with a recommendation and evidence links for
the controller. Controllers explain the combined effect and tradeoffs once.
Name both approaches. Verify the baseline, distinguishing historical,
rerun and matched results. Use `harness-explain` for harder comparisons.

At `await_merge`, link the PR and recommend a decision. Ask only for missing
authority. With merge authorization, continue with `harness-land`.
