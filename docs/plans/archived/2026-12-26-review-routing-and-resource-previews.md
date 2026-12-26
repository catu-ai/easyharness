---
template_version: 0.3.0
created_at: "2026-12-26T21:47:49+08:00"
approved_at: "2026-12-26T21:47:54+08:00"
source_type: github_issue
source_refs:
    - https://github.com/catu-ai/easyharness/issues/248
    - https://github.com/catu-ai/easyharness/issues/177
    - https://github.com/catu-ai/easyharness/issues/278
size: L
workflow_profile: coordinated
---

# Route review submissions and preview managed changes

## Goal

Reviewers can retry a misplaced submission in the intended worktree.
Agents see the paths they need to act. Maintainers can inspect the text
an installation or removal would change before making that change.

### Decisions and Constraints

- Use the absolute submission file already assigned by the round. Require
  that exact path as input. Drop stdin, arbitrary and relative review inputs
  because they lose the worktree distinction. Keep the existing round IDs.
- Keep plan, reviewer and diagnostic information. Control files remain
  internal. Preserve the on-disk workflow.
- Reuse managed resource planning. A text preview and a structured action
  preview are separate, mutually exclusive requests.

## Scope

### In Scope

- Review handoff, submit validation, recovery, status and workflow guidance.
- Shared lifecycle and review abort results and their command schemas.
- Instructions and skills install and uninstall previews for existing targets,
  regression tests, CLI help, specs and managed guidance.

### Out of Scope

- Reviewer identity checks, sibling searches, new release workflows,
  aggregate init previews, releases, version changes and downstream installs.

## Acceptance Criteria

- [x] Two worktrees sharing a commit and round ID reject each other's
      handoff without completing or damaging either review. The original
      input still succeeds from its assigned root. Status and guidance
      show how to submit and verify the result.
- [x] Lifecycle results omit pointer and local state paths. Review abort
      omits the ledger path. Plan moves, troubleshooting information and
      reviewer handles remain usable and command schemas match.
- [x] Each granular install and uninstall supports a read-only unified
      text diff matching the planned edits. No change gives empty success.
      Obstructions fail without partial edits or misleading previews.
      Structured dry runs and ordinary operations retain their roles.

## Review Focus

- Try the exact command from worktree A in worktree B with the same HEAD,
  plan and round. Can it complete in B or leave A unusable?
- Are control paths absent without masking the file a reviewer must edit
  or the location of a plan after a move?
- Compare preview with apply for mixed user and managed text, additions,
  deletions and stale skill files. Check no-op and late obstruction paths
  for writes, leaked partial output and misleading success.

## Deferred Items

- None.

## Validation Strategy

- Run targeted regressions and a CLI exercise in disposable workspaces.
  Compare generated contracts and bootstrap assets, run Go vet and the
  repository validation suite. Check handoff and preview behavior together.

## Closeout

- Archived At: 2026-12-26T21:58:03+08:00
- Revision: 1
- Validation: Repository tests, Go vet, race tests for the changed services
  and CLI, generated schemas and bootstrap checks passed. Two linked
  worktrees reproduced the old misroute and verified recovery. All four
  previews worked with filesystem writes denied and matched ordinary
  operations on writable copies. A one-line edit in 486 lines produced
  an 11-line preview.
- Review: Independent full review passed at 6d8aedb. Checks included a
  project-owned relative skill link, empty stale files, obstructions and
  a repeated round ID at the same commit.
- Delivered: Reviewers get a command bound to their assigned file.
  Lifecycle and abort results omit internal paths. Managed install and
  uninstall commands can preview the text changes with --diff.
- Not Delivered: Preview does not guarantee write permission or make
  later multi-file writes atomic. No release or downstream installation.
- Follow-Up Issues: NONE
