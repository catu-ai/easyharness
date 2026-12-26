---
template_version: 0.3.0
created_at: "2026-12-26T16:51:41+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Let people steer work from the conversation

## Goal

A person who never opens the plan, diff or PR can catch a wrong outcome
early and understand what actually shipped. One controller handles the work.

### Decisions and Constraints

- Explain what the person will see, including surprising defaults. Resolve
  factual questions independently. Ask about consequential tradeoffs that
  remain open. A plan cannot silently supply a preference or new authority.
- Follow explicit delegation. Keep current approval and independent review
  requirements. Use the repository's actual checks, including local tests.

## Scope

### In Scope

- Simplify managed instructions and skills for discovery, planning, execution,
  review, PRs and landing. Sync the repository copies and align affected docs.

### Out of Scope

- UI removal, changes to CLI behavior or plan format, new skills, downstream
  installs and changes to other repositories.

## Acceptance Criteria

- [ ] Before approval the controller conveys the expected result and material
      choices directly. A simple change needs no invented design question.
- [ ] A worker or reviewer can spot a change in meaning against the original
      request, raise it before commitment and continue unaffected work.
- [ ] Delivery shows the change, evidence, relevant deviations, judgment,
      uncertainty and the decision still needed. PRs lead with the result
      and use a concrete example when useful. No mandatory questionnaire.

## Review Focus

- Can a plausible but misleading substitute pass unnoticed? Can routine work
  proceed without extra check-ins? Check that delegation stays within its grant.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Make intent and results visible in the conversation

- Done: [ ]
- Outcome: The installed guidance and handoffs meet the acceptance criteria.
- Covers: All three criteria.

## Validation Strategy

- Check generated copies and repository tests. Exercise paired scenarios with
  fresh agents, including a simple edit, a missing comparison, a silent default
  and a merge handoff. Compare a proposed PR body with a real example.

## Closeout

- Validation: PENDING_UNTIL_ARCHIVE
- Review: PENDING_UNTIL_ARCHIVE
- Delivered: PENDING_UNTIL_ARCHIVE
- Not Delivered: PENDING_UNTIL_ARCHIVE
- Follow-Up Issues: NONE
