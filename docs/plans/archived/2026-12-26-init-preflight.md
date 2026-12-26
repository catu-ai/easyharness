---
template_version: 0.3.0
created_at: "2026-12-26T23:33:40+08:00"
approved_at: "2026-12-26T23:34:23+08:00"
source_type: direct_request
source_refs: []
size: S
---

# Check bootstrap targets before writing

## Goal

Make `repo init` and standalone installs agree about blocked targets. At
`54cc96f`, a dangling `.agents/skills` link fails the skills dry run, but
init previews nine creates. Applying init writes `AGENTS.md` before failing
with an empty action list.

### Decisions and Constraints

- Reuse the install service's directory check. Missing directories can be
  created and a shared skills root can be a working link.
- Plan all targets before writing. Keep the JSON shape and report completed
  changes if a later operation fails. Do not promise atomic writes.

## Scope

### In Scope

- Instructions, skills and config target checks for init and corresponding
  resource commands, shared write reporting, bootstrap spec and regressions.

### Out of Scope

- Working directory selection, permission probes, rollback, new CLI flags,
  release and downstream installation.

## Acceptance Criteria

- [x] Init and matching standalone previews and applies reject dangling
      target directories or blocked ancestors without changing any files.
      Init also rejects direct file and directory conflicts between its
      planned targets. Failures identify the problem with no actions.
- [x] Missing directories and a linked shared skills root still work.
      Preview leaves files alone, apply preserves the link and unrelated
      content, and a second init needs no changes.
- [x] If a write fails after planning, the result reports failure, names
      the failed path and lists the completed changes only.

## Review Focus

- Check both a broken link and the same link pointing at a shared directory.
  Include a blocked last target with existing user instructions. Compare the
  filesystem with the returned actions after a late failure.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Share target checks before planning writes

- Done: [x]
- Outcome: Aggregate and individual commands catch blocked destinations before writing and accept valid links.
- Covers: Criteria 1 and 2
- Check: Compare previews and applies on broken, shared and missing targets, including overrides and config.

### Step 2: Report completed changes when a write fails

- Done: [x]
- Outcome: The shared apply path returns completed changes with the error. Document both failure modes.
- Covers: Criterion 3
- Check: Force a deterministic failure after a successful change and check the result against disk.

## Validation Strategy

- Run install and CLI regressions, exercise the rebuilt CLI in disposable
  repositories, then run `scripts/validate` and `go vet ./...`.

## Closeout

- Archived At: 2026-12-26T23:41:21+08:00
- Revision: 1
- Validation: Repository tests, Go vet, focused race tests, bootstrap and
  contract checks passed. CLI runs confirmed zero writes for broken links
  and successful reruns through a valid shared link. A read-only final
  config directory produced eight completed changes, then zero on retry.
- Review: Independent full review at af3ec82 found linked path collisions
  and instructions inside a managed package. Linked review at e385358
  confirmed both fixes, including a valid sibling directory.
- Delivered: Init and standalone installs check destinations before writing.
  Init resolves existing links and checks managed package boundaries.
  Failed writes report the failing path and completed file changes.
- Not Delivered: No rollback or permission probe. Path checks leave existing
  hard-link and case-insensitive filesystem alias risks unchanged. No release
  or downstream installation.
- Follow-Up Issues: NONE
