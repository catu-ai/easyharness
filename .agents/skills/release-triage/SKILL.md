---
name: release-triage
description: Assess release readiness after an easyharness PR lands or when reviewing version scope. Repository use only, advisory.
---

# Release triage

Apply [release policy](../../../docs/releasing.md). Compare `VERSION` and
the latest release with merged changes, required checks and known blockers.

- Recommend a patch for a useful repair or low-risk follow-up. A milestone
  is optional.
- Recommend a minor only when a concrete milestone delivers a coherent
  user outcome and all release-critical issues are resolved.
- Reshape the milestone first if its promise or scope is unclear.
- Otherwise batch the work. Treat missing readiness evidence as unknown.

Give one recommendation and the deciding fact when it affects the user's
next decision. Keep routine assessments in the work record. This skill
grants no authority to change issues, milestones or versions, open a
release PR or publish.
