---
template_version: 0.3.0
created_at: "2026-12-27T11:34:25+08:00"
approved_at: "2026-12-27T11:34:47+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Delegate attention with a small controller skill

## Goal

Let one controller own independent outcomes through delivery. A short request
should suffice without the user relaying decisions or piecing together results.

### Decisions and Constraints

- The user delegated this implementation and merge. Keep plan and merge authority distinct.
- Prefer resumable Codex threads or Claude Code App sessions for independent work.
  Keep bounded help available and simple tasks direct.
- Pay for the skill by removing repetition across the installed instructions.

## Scope

### In Scope

- Managed guidance, mirrored assets, installation checks, usage and a paired Codex trial.

### Out of Scope

- CLI changes, Claude Code App trials, releases and downstream refreshes.

## Acceptance Criteria

- [x] The pack installs the controller and retains review, approval and recovery boundaries with fewer total instruction words and lines than v0.8.0.
- [x] Fresh Codex threads run the same short request on both packs. Record delegation, attention cost, combined correctness, evidence usability and limits.

## Review Focus

- Can two individually valid worker answers lead to a wrong combined decision?
  Check that suppressing routine chatter still leaves real user decisions visible.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Route independent work to a controller

- Done: [x]
- Outcome: Short briefs, durable owners, delegated decisions and one combined handoff fit the existing budget.
- Covers: Installed guidance and authority boundaries.
- Check: Compare the whole pack, run sync and installation tests and repo validation.

### Step 2: Compare actual thread behavior

- Done: [x]
- Outcome: A paired run distinguishes observed behavior from claims about general reliability.
- Covers: Short request, worker briefs, attention and usable results.
- Check: Inspect actual thread messages, independent assignments, local evidence and conclusions against fixed inputs.

## Validation Strategy

- Exercise both installation layouts and a repeat refresh. Compare with v0.8.0.
- Use isolated local analysis with no real trial PRs. Count visible updates separately from
  requests for user intervention. Measure actual worker briefs, check links after handoff
  and note any platform limits or confounds.

### Trial observations

Eight fresh Codex desktop controllers (GPT-6.3 Astra, ultra) used paired
local worktrees and the [export case](../../testing/agent-behavior.md#one-export-configuration).
Only managed instructions and skills differed between paired file trees. Each used
the same short Chinese request within its pair, without naming the skill.
All four candidates read it. Ten real worker threads returned results.
Every controller correctly rejected all pools and produced a local report.

| Request | v0.8.0 | Candidate |
| --- | --- | --- |
| Dispatch, 76 characters | 224 + 225 | Initial guidance, 673 + 679 and two follow-up messages |
| Dispatch restricted to the group, 85 characters | 450 + 453 | Intermediate guidance, requested permission again and delivered solo |
| Inherit two workers' reports, no dispatch | 771 drafted | Final guidance, 364 drafted |
| Repeat original dispatch, 76 characters | 208 + 202 | Final guidance, 183 + 183 |

Figures count Unicode characters in initial worker prompts including paths
and routing. Drafts exclude Markdown quote markers. The first candidate
repeated the request and addresses. We replaced vague brevity advice with
an example and clarified what to do if dispatch is blocked.

The final live pair each opened two independent threads, posted two visible
updates including the introduction, requested no user decisions and sent
no follow-up messages. Both final reports reproduced from copied local data.
The handoff replay had two updates on baseline and three on the candidate.
The restricted candidate counted the parent as part of its group, read it
and asked for authority before proceeding locally. Several controllers,
including both final live controllers, read parent history. Only the handoff
pair isolated both sides from parent messages. This was not a blind trial.
One matched run per variant cannot establish lower interruption rates.
This exercised local analysis, not production PRs or Claude Code App.

## Closeout

- Archived At: 2026-12-27T11:47:38+08:00
- Revision: 1
- Validation: Repo validation, vet, module and generated asset checks passed. Both installation layouts preserved local rules through v0.8.0 refresh and a repeat run. Installed guidance including metadata fell from 305 lines and 2,158 words to 303 lines and 2,087 words.
- Review: Independent full review caught ambiguous permission for lightweight plans. Restored explicit human approval of the profile itself. Linked delta review passed. Trials preceded this Plan-only wording correction. Controller guidance stayed unchanged.
- Delivered: One optional controller skill, shorter shared guidance and an export case. Final paired live controllers used two real workers each and both refused to combine incompatible results.
- Not Delivered: No CLI changes, release, downstream refresh or Claude Code App evaluation. The trials do not establish fewer interruptions.
- Follow-Up Issues: NONE
