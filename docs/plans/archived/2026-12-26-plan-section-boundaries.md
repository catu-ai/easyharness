---
template_version: 0.3.0
created_at: "2026-12-26T23:33:39+08:00"
approved_at: "2026-12-26T23:34:13+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Use the same Closeout section for lint, archive and reopen

## Goal

Let archive and reopen update the same Closeout that lint reads. Searching
for a literal heading followed by two newlines misses valid plans and can
overwrite an earlier subsection with the same name.

### Decisions and Constraints

- Reuse the plan parser's level-two heading boundaries. Keep the existing
  Markdown rules, CLI and review requirements.

## Scope

### In Scope

- Locate section bodies during parsing and edit only the real Closeout body.
- Exercise both transitions with Windows and Unix line endings, optional
  blank lines after the heading and an earlier `### Closeout`.

### Out of Scope

- A general Markdown parser, template changes and merge review policy.

## Acceptance Criteria

- [x] Lint and both transitions agree on the level-two section. Edits preserve all bytes outside its body, including frontmatter and earlier subsections.
- [x] With LF or CRLF and with or without a blank line, archive adds the timestamp and revision once. Reopen removes them and flags the original Closeout values for update. Both outputs pass lint.

## Review Focus

- Put a distinct bullet under `### Closeout` before `## Closeout`. The
  wrong edit can still pass lint. Compare the complete result of each
  transition and check that the earlier bullet stays untouched.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Capture section boundaries in the plan parser

- Done: [x]
- Outcome: A parsed plan can replace a section body up to the next level-two heading or end of file.
- Covers: Criterion 1
- Check: Test exact preservation around a replacement and a missing section in the plan package.

### Step 2: Use the parsed Closeout for both lifecycle edits

- Done: [x]
- Outcome: Archive and reopen update the intended fields without literal heading searches.
- Covers: Criteria 1 and 2
- Check: Run lifecycle regression cases for the heading and newline variants, then the full Go suite.

## Validation Strategy

- Compare expected and actual files after each transition, including
  continuation lines and line endings. Run `go test ./...` and
  `git diff --check`.

## Closeout

- Archived At: 2026-12-26T23:38:42+08:00
- Revision: 1
- Validation: All five regression cases failed on 54cc96f and passed with
  the fix, including exact file comparisons and archived review coverage.
  The full Go suite, targeted go vet, git diff --check and CLI replays of
  two archive and three reopen examples passed.
- Review: Independent full review passed on 8d5a820 with no findings. Extra
  cases covered Unicode, header comments, heading spaces and no final newline.
- Delivered: Archive and reopen now edit the Closeout body identified by
  the plan parser, preserving the original frontmatter and other sections.
- Not Delivered: None within scope.
- Follow-Up Issues: NONE
