---
template_version: 0.3.0
created_at: "2026-12-26T17:24:43+08:00"
approved_at: "2026-12-26T17:26:12+08:00"
source_type: direct_request
source_refs: []
size: L
---

# Remove the built-in UI and keep the Go CLI self-contained

## Goal

The user works through chat and wants a Go CLI without a built-in UI. Agents
must still be able to run, inspect and recover the entire workflow. Building
and releasing the CLI should require no frontend tooling.

### Decisions and Constraints

- Remove both browser commands and the local HTTP API outright. Provide no
  replacement TUI, compatibility commands or server.
- Retire the watchlist and Timeline. Only the UI consumes the event history
  in this repository. Outside readers may exist and will stop seeing new
  entries. Leave existing files in place without reading or migrating them.
- Preserve the CLI's JSON contracts, workflow rules, locks and recovery
  guarantees for actual state, review and evidence writes.

## Scope

### In Scope

- Remove automatic workspace registration, Timeline snapshots, event writes,
  their dedicated locks and rollback hooks. Keep shared status helpers.
- Remove `web/`, embedded assets, server and browser launch, dashboard,
  workspace actions and UI projections. Retire the four UI resource schemas
  and the event artifact schema through the Go registry and contract sync.
- Update help, README, current specs and proposals, development and release
  docs, tests, scripts, CI and release jobs, including Homebrew smoke setup.

### Out of Scope

- Rewriting historical plans or supplements, changing managed skills,
  cleaning user files or caches, and changing other worktrees or branches.
- Replacing the removed features with a new event feed or audit log.

## Acceptance Criteria

- [x] 1. Existing watchlist and event files stay untouched, even when malformed
  or inaccessible. Fresh runs create neither file nor their dedicated locks.
- [x] 2. Plan approval, status, execution, review and recovery, archive and
  reopen, evidence submission and refresh, and land completion preserve their
  results and records. Core write failures still roll back related changes.
- [x] 3. `harness ui` and `harness dashboard` exit 2 as unknown commands and
  disappear from help. No embedded server, web assets or UI contracts remain.
  Current docs describe the CLI and generated schemas match the registry.
- [x] 4. A clean checkout can build, install, validate and package the CLI
  without Node.js, pnpm, Corepack, Playwright or prebuilt frontend assets.
  Release archives retain their version metadata and checksums.

## Review Focus

- A broken `events.jsonl` currently undoes a successful `execute start`.
  With that path blocked, confirm a fresh `status` sees the start. Then fail
  the current-plan write instead and confirm the start rolls back. Check the
  same distinction for review ledger and state, and paired CI and sync writes.
- Check that removing UI helpers preserves status lock handling and last-landed
  context. Look for hidden frontend requirements in smoke fixtures and CI.

## Deferred Items

- None.

## Work Breakdown

### Step 1: Separate workflow persistence from display history

- Done: [x]
- Outcome: Workflow commands stop touching display files and still recover from core write failures.
- Covers: Criteria 1 and 2.
- Check: Run focused CLI, lifecycle, review and evidence tests with blocked display paths and injected core failures.

### Step 2: Remove the browser stack and frontend build requirements

- Done: [x]
- Outcome: The Go CLI ships without browser commands, server, UI schemas or frontend tooling.
- Covers: Criteria 3 and 4.
- Check: Verify help and exit codes, run `scripts/sync-contract-artifacts --check`, and test a clean install and release build.

## Validation Strategy

- Use isolated Git workspaces and home directories. Seed malformed files in
  both the configured watchlist and event paths and compare bytes after the
  workflow. Repeat with blocked paths and with no prior files. Cover default
  and custom runtime roots.
- Exercise built-binary workflows through review abort and replacement,
  archive and reopen, evidence and merge readiness, then land back to idle.
  Keep lock contention, failure recovery and schema tests for remaining commands.
- From clean tracked sources with frontend tools absent from PATH, run
  `go build ./...`, `scripts/install-dev-harness` with an isolated
  install directory, `scripts/validate-release` and `scripts/build-release`
  with a test version. Verify checksums and run the host archive's binary.
  No release upload or tap update is needed.

## Closeout

- Archived At: 2026-12-26T17:41:59+08:00
- Revision: 1
- Validation: A clean macOS arm64 checkout at `abe9e5f` passed build,
  isolated install, contract and bootstrap checks, and `scripts/validate-release`
  with cached Go modules, downloads disabled and no frontend tools. Checksums
  passed for four macOS and Linux archives. The macOS arm64 binary reported
  the expected version and commit. Exported sources under an ignored parent
  directory passed `scripts/validate`.
- Review: `review-001-full` found a partial state write on directory access
  failure and missing ignore rules for nested caches. `review-002-delta`
  verified both repairs. `review-003-delta` passed at `abe9e5f` after
  isolating the ignore test and syncing main. No findings remain open.
- Delivered: Removed both browser commands, HTTP service, frontend build
  and display history. A malformed event file no longer blocks execution.
  The CLI preserves existing display files and rolls back a failed start
  when it cannot save the current plan pointer.
- Not Delivered: No replacement UI, data migration, release or tap update.
  Only the macOS arm64 archive was run locally.
- Follow-Up Issues: NONE
