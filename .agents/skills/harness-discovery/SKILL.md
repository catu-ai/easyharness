---
name: harness-discovery
description: Explore an unclear problem or a proposed fix that may miss the goal before planning. Answer factual questions directly. Use harness-execute for work already approved.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Discovery

Investigate before asking. Compare the user's experience with what the
repository, prior decisions or data show. The user may still be working out
the problem. Treat both their proposed remedy and your reading as hypotheses.
Keep the discussion in chat. Leave tracked files and workflow state untouched.

Find the example that separates plausible answers. If someone wants a
familiar progress bar for a resumed 100-day job, show what happens after
40 days with 60 remaining. A library default might show 40/60. Recommend
40/100 for whole-job progress. Preserve the old denominator if historical
reports explicitly depend on it.

Give your best judgment. A consequential choice only the user can make
deserves a focused question with the concrete tradeoff. Resolve the parent
choice before exploring dependent details. Skip questions that won't change
the decision. Use `harness-explain` when seeing the alternatives helps.

When the outcome is clear, carry the constraints, reasons and any remaining
assumptions into `harness-plan`. Proceed without a separate discovery sign-off.
