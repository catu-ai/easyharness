---
name: issue-triage
description: Review, classify or close easyharness GitHub issues, including backlog sweeps. Repository use only.
---

# Issue triage

Read the issue, prior reasoning and linked plans or releases. Check the
current behavior. What breaks today, for whom, and what would fix it?
Keep concrete needs open. A possible extension alone can live in a closed
issue until a real use case changes the decision.

Keep applicable type labels (`bug`, `enhancement`, `documentation`,
`question`). For an open issue choose one:

- A concrete version milestone for work required to ship that release.
- `state/accepted` for agreed work without a release.
- `state/needs-info` when a specific missing fact blocks judgment.
- `state/deferred` for a real need with a reason to wait.

On authorized closure use `completed` for verified resolutions and
`not_planned` for declined scope. Clear obsolete `state/*` labels. Preserve
unrelated labels and history. On first triage or a changed decision, leave
a short issue comment explaining why and when to reconsider. Skip duplicate
comments. Verify the resulting state.
