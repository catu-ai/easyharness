---
template_version: 0.3.0
created_at: "2026-12-26T23:34:17+08:00"
approved_at: "2026-12-26T23:35:10+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Identify the workspace before acting in a subdirectory

## Goal

At 54cc96f, a root plan disappears from `harness status` inside `internal/`.
The same move turns a clean bootstrap preview into nine proposed creations.
Point the caller back to the owning workspace before any implicit operation
can claim the project is idle or write to the wrong directory.

### Decisions and Constraints

- Require running workspace commands at the root when a parent owns the
  workspace. A retry costs one directory change and keeps relative targets
  and the review submission directory unambiguous.
- Use the nearest `.harness/config.yaml`, including an invalid manifest.
  Without a manifest, recognize a default active plan or current-plan pointer.
  Inspect the directory containing a `.git` file or directory, then stop.
  Without workspace evidence, keep the caller's directory.
- Allow deliberate nested setup with `--here` on `repo init` and
  `repo config init`, including previews. A nested manifest wins even when
  the outer workspace has a plan and the inner one is idle.

## Scope

### In Scope

- Share the directory check across status, lifecycle, review, evidence and
  repo commands. Keep explicit template and lint file paths, help, version
  and user-scoped targets independent of workspace discovery.
- Explain the retry and nested setup in CLI help and the public contract.

### Out of Scope

- Bootstrap target preflight, changes to installer ownership, state formats,
  Git checkout management, releases and downstream upgrades.

## Acceptance Criteria

- [x] Below a workspace, status and repo init preview and apply fail with
  actionable JSON identifying the root. Implicit workspace operations leave
  both directories untouched. Commands at the root still work.
- [x] Explicit nested setup previews and applies in place. The nearest
  workspace wins, including config-free plan state. Discovery stays inside
  ordinary and linked worktrees. Unmarked directories keep local defaults.
- [x] Help, user-scoped installs and explicit plan file commands still work
  from subdirectories. Documentation explains the directory rule.

## Review Focus

- An idle child with its own config must hide an active outer plan. A child
  with no markers inside a separate worktree must also stay independent.
  Check preview and apply against the same directories.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Identify the owning directory

- Done: [x]
- Outcome: Implicit workspace commands stop at the nearest project and give
  a retry path before reading a snapshot or applying changes.
- Covers: First and second criteria.
- Check: Reproduce the original failure, then test root and child calls,
  default plan state, nested markers and both forms of Git boundary.

### Step 2: Support deliberate nested initialization

- Done: [x]
- Outcome: The two init commands support an explicit child root. Help and
  docs explain when to change directory and when to initialize here.
- Covers: Second and third criteria.
- Check: Exercise preview, apply, repeat, child status, parent isolation,
  explicit paths and user scope with a built CLI.

## Validation Strategy

- Run focused CLI tests, the real binary from temporary directories,
  `go test ./...` and `git diff --check`. Compare outputs and filesystem
  effects for successful and rejected operations.

## Closeout

- Archived At: 2026-12-27T01:19:55+08:00
- Revision: 1
- Validation: At 3c0099a, `go test -count=1 ./...`, `go vet ./...` and
  `git diff --check` passed. Real CLI checks covered clean failures without
  writes, nested and linked Git worktrees, active and archived retries,
  and three custom layouts through execution and initialization preview.
- Review: Initial review prompted fixes to config-free plan lookup and
  JSON errors. After worktree recovery a fresh full review at 8277571
  verified both and found a configured runtime mistaken for a child.
  The linked delta passed at 3c0099a after the ownership fix.
- Delivered: Misplaced commands identify the workspace root and stop.
  Both init commands support an explicit nested workspace with `--here`.
  Configured plan and runtime directories stay with their owner.
- Not Delivered: No release or downstream upgrade was in scope.
- Follow-Up Issues: NONE
