---
template_version: 0.3.0
created_at: "2026-12-26T16:51:41+08:00"
approved_at: "2026-12-26T17:21:10+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Let people steer work from the conversation

## Goal

The agent helps the user work out what will solve their problem, catches
misunderstandings while the user is away and explains the result in chat.
The user can steer the work without reading a plan, diff or PR.

### Decisions and Constraints

- A direct agent can do simple work itself. For parallel work the same agent
  acts as controller and owns integration and communication.
- Separate the user's problem, suggested approach and explicit constraints.
  Check the proposal and the controller's own interpretation against a
  concrete case that could change the recommendation. Respect a settled
  tradeoff unless new evidence changes its consequences.
- Show the intended outcome and surprising defaults before work starts.
  Resolve what the evidence can. Ask only for a decision that still matters.
- The user clarified that results often arrive long after options were named.
  Describe both sides of a comparison in each standalone handoff and visual.
  Keep exact identifiers for lookup and verify what the baseline represents.
- Assume the user may then be away. Within the grant, choose the best
  reversible path that preserves intent and disclose the choice at handoff.
  If a tradeoff exceeds the grant, isolate it, finish everything else and
  bring back a concrete comparison. Silence grants no new authority.
- Follow explicit delegation. Keep current approval and independent review
  requirements. Use the repository's actual checks, including local tests.

## Scope

### In Scope

- Simplify managed instructions and skills for discovery, planning, execution,
  review, PRs and landing. Sync the repository copies and align affected docs.
- Add harness-explain for on-demand or proactive visual explanations of
  findings, proposals and results, including standalone HTML.

### Out of Scope

- UI removal, changes to CLI behavior or plan format, other new skills, downstream
  installs and changes to other repositories.

## Acceptance Criteria

- [x] Before approval the controller shows the expected result in chat. If
      the proposal misses the goal, explain why and recommend a better path.
      Respect firm constraints and invent no objection or question for a
      simple edit.
- [x] Workers and reviewers check actual behavior against the original intent.
      The controller handles routine decisions without waiting, preserves the
      agreed result and pauses only actions that really need new input.
- [x] Delivery shows the change, relevant deviations, judgment, uncertainty
      and the decision still needed. PRs lead with the result and can be read
      in a minute. Show evidence that matters. Omit routine checklists.
- [x] The installed Explain skill works across phases without a new gate.
      It supports a self-contained visual with grounded examples and keeps
      simple explanations in chat.

## Review Focus

- Could the controller mistake a suggestion for a requirement or override a
  real constraint? Can a plausible substitute pass unnoticed? Can the team
  keep working overnight without inventing permission or preferences?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Make intent and results visible in the conversation

- Done: [x]
- Outcome: The installed guidance and handoffs meet the acceptance criteria.
- Covers: All four criteria.

## Validation Strategy

- Check generated copies and repository tests. With fresh agents, vary only
  whether a familiar default is an example or a requirement. Expect different
  recommendations. Include an unresolved user preference, a simple edit, a
  missing comparison, overnight work and a merge handoff. Compare a PR body
  with a real example. Open a generated explanation and check its behavior.

## Closeout

- Archived At: 2026-12-26T17:33:16+08:00
- Revision: 1
- Validation: Repository checks, skill validation, fresh installs with both
  layouts and an upgrade preserving custom skills passed. Scenario trials
  distinguished a suggestion from a constraint, handled a simple edit without
  questions and kept a partial ranking provisional. A visual trial exercised
  changing the assumptions and reading the comparison without option IDs.
- Review: Independent review found missing guidance for rewritten history and
  an unclear boundary between candidate review and publication. Restored both
  and checked the added comparison guidance in a passing delta review.
- Delivered: Shorter managed instructions and skills for direct and delegated
  work, chat decisions and handoffs, one-minute PRs and visual explanations.
- Not Delivered: No CLI or authority changes. The trials cover selected cases
  and do not establish how often agents will follow the guidance in practice.
- Follow-Up Issues: NONE
