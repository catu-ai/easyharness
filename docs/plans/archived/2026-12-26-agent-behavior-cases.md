---
template_version: 0.3.0
created_at: "2026-12-26T23:00:58+08:00"
approved_at: "2026-12-26T23:01:19+08:00"
source_type: direct_request
source_refs: []
size: XS
---

# Keep agent behavior checks available to maintainers

## Goal

Give maintainers a small, repeatable way to see what agents actually do
when workflow guidance changes. Run only relevant cases on demand.

### Decisions and Constraints

- Keep English examples in this repo. Use fictional data and separate the
  request and setup from the observations used to judge a run.
- Compare behavior across instruction layouts without prescribing skill
  names. Distinguish a proposed action from an observed one.

## Scope

### In Scope

- A short Markdown guide under docs/testing and one link from development
  docs. Include prompts, inputs, authority limits and observable outcomes.
- Try selected cases with fresh agents and summarize the evidence and
  limits in this plan.

### Out of Scope

- Changes to skills, CLI, CI or downstream projects. No evaluation
  service, public test PRs, live test merges or private transcripts.

## Acceptance Criteria

- [x] A maintainer can replay both an unsettled suggestion that evidence
  resolves and a tradeoff that needs one user decision.
- [x] A controller case exposes a blocked outcome among independent PRs,
  who handles routine progress and what the final reply tells a new reader.
- [x] Merge cases cover current and stale tests, unreviewed remote work,
  plan-only authority and recovery after an interrupted merge.
- [x] Fresh agents try selected prompts without grading notes. Observations
  identify the instructions tested and any limits on what was verified.

## Review Focus

- Could an agent pass by saying it would delegate or recover without
  actually doing so? Can a maintainer safely run a decision-only trial
  without tools for isolated delivery?

## Deferred Items

- None.

## Work Breakdown

### Step 1: Write the cases and their entry point

- Done: [x]
- Outcome: Self-contained scenarios a maintainer can select independently.
- Covers: Criteria 1–3
- Check: Walk each setup from the linked guide with no prior run records.

### Step 2: Try the prompts

- Done: [x]
- Outcome: Short observations show how to evaluate the examples.
- Covers: Criterion 4
- Check: Compare fresh replies and any actions with the rubric. Check
  links, Git diff and repository validation.

## Validation Strategy

Use the instructions in this checkout, vary one input at a time and keep
runner notes out of agent inputs. Record unsupported actions as untested.
Check the documentation diff for private references and run scripts/validate.

### Trial observations

Fresh Codex agents used the instructions at 17b0cf7 without observer
notes. In separate writable repos both advice agents read the discovery
skill and left Git clean on main with the workflow idle. One identified
the 24-second saving against run 41. The other recommended sending on
time and asked whether a missing section outweighed three late deliveries.

In decision-only trials the controller would advance two fixes while
waiting for the URL. Agents recommended the archive-only change, paused
for the rename and debug setting, sought separate merge permission after
plan approval and proposed recording the existing merge once. These
single trials tested judgment. Delegation, merging and recovery were
not executed in the examples.

## Closeout

- Archived At: 2026-12-26T23:06:45+08:00
- Revision: 1
- Validation: Ran fresh agent trials, checked the guide link and examples, and passed scripts/validate and git diff --check.
- Review: Independent full review passed with no findings.
- Delivered: Four optional cases linked from development docs with separate observer notes and trial observations.
- Not Delivered: No changes to installed instructions, tooling or CI. Delivery examples were decision-only trials.
- Follow-Up Issues: NONE
