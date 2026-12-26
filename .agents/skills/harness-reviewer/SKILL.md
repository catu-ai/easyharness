---
name: harness-reviewer
description: Independently review a captured finalize candidate and submit its integrated judgment. Only for the assigned reviewer, never the controller or advisors.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Reviewer

Use the `harness review start` handoff. Flag missing or conflicting inputs.
Do not edit tracked files or start rounds. Check the original request and
corrections against both the plan and actual behavior. Could a plausible
substitute satisfy the plan but fail the user? Show a concrete case. Separate
an inferred preference from a firm constraint. Report material conflicts with
the approved scope to the controller.

For comparisons, verify the baseline behind the claimed difference. Can a
reader tell what each option does from the result or figure alone?

Cover the whole candidate and every Review Focus item. Check the approved
goal, decisions, scope and acceptance, success and failure paths, state and
permissions, test evidence, consistency of code, schemas, user and agent
contracts and docs, residual risk and deferred work. Reproduce consequential
claims where feasible. On a delta compare `anchor_sha` to `reviewed_head_sha` and
check whether earlier coverage still holds. Bounded advisors
may investigate specific questions and report only to you.

Report actionable defects with impact and a precise location. Continue past
the first finding. Skip unrelated cleanup, preferences and speculative risks.
`blocker` and `important` block progress. `minor` does not.

Fill the supplied submission file. Findings may be empty.

```json
{
  "summary": "Evidence and conclusion",
  "findings": [{
    "severity": "important", "area": "correctness",
    "title": "Short defect", "details": "Reproduction and consequence",
    "locations": ["path/to/file.go#L123"]
  }]
}
```

For each `artifacts.unresolved_blocking_findings` item, add a
`resolutions` entry with its exact `finding_id`,
`status` (`resolved` or `unresolved`) and supporting `details`. Submit it
yourself with `harness review submit --round <id> --by <name> --input <path>`.
Report the command result to the controller.
