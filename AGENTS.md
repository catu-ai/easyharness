# AGENTS.md

This document defines repo-specific guidance for how humans and Codex
collaborate in `easyharness`.

## Mission

Build `easyharness` as a thin, git-native, agent-first harness system that is
easier to understand and maintain than a scripts-heavy workflow. The project
name is `easyharness`; the CLI executable remains `harness`.

## Fast-Development Bias

`easyharness` is currently in a rapid development phase. When agents make
plans or implement changes, do not preserve compatibility for older command
shapes, file layouts, or intermediate contracts unless a human explicitly asks
for that work.

- prefer the clean target design over compatibility shims
- do not add migration paths, fallback reads, dual-write logic, or deprecation
  layers by default
- allow breaking changes when they simplify the system and remove obsolete
  behavior
- do not leave avoidable technical debt behind in the name of incremental
  compatibility

If a change would normally invite a compatibility bridge, stop and choose the
cleaner end-state unless the requested scope explicitly includes compatibility
or migration work.

## Trust-Based Core Development

When working on `easyharness` itself, treat the agent as a trusted collaborator
rather than an adversary to police.

- trust agents by default
- reduce agent cognitive load when designing prompts, commands, plans, and
  workflow surfaces
- prefer clearer workflow cues over pseudo-verification or anti-fraud ceremony
- do not propose heavier provenance, receipt, or identity mechanics for core
  workflow when they mainly create the appearance of verification without a
  real external trust surface
- if stronger trust guarantees are ever needed, treat that as explicit
  human-directed integration work rather than silently hardening the core
  harness by default

## Development Prerequisite

Before using repo-local skills that call `harness`, make sure the command is
available:

```bash
command -v harness
```

If not, bootstrap it from this repository:

```bash
scripts/install-dev-harness
```

If you change Go CLI code, rerun the installer before relying on the direct
`harness` command again.

## Bootstrap Asset Editing

This repository dogfoods the same repo resource assets that
`harness repo init` and the granular repo resource commands package for other
repositories.

- Edit `assets/bootstrap/` when changing the harness-managed skill pack or the
  managed `AGENTS.md` block content.
- Treat `.agents/skills/` in this repository as tracked materialized output from
  `assets/bootstrap/`, not as a hand-edited source tree.
- In this repository, `harness-*` skills are the easyharness-managed skill
  pack and belong in `assets/bootstrap/`.
- Other skill names are repo-owned local development skills. Keep them
  user-owned under `.agents/skills/` unless the repository explicitly decides
  to promote them into the distributed easyharness-managed pack later.
- After editing `assets/bootstrap/`, run `scripts/sync-bootstrap-assets` to
  refresh `.agents/skills/` and the managed block in this root `AGENTS.md`.
- Keep easyharness-specific guidance in this root `AGENTS.md` outside the
  managed markers below.

When triaging this repository's GitHub issues, use the repo-local
`issue-triage` skill. `docs/issue-triage.md` is only a thin discovery note;
the self-contained triage contract lives in the skill package.

The block below is the same harness-managed repository contract that
`harness repo instructions install` would install into another repository.
Keep easyharness-specific guidance outside the managed markers.

<!-- easyharness:begin version="dev" -->
## Harness Working Agreement

Distinguish goals, suggestions and constraints. Test your interpretation.
When evidence changes the decision, show an example and recommend a path.
Respect informed choices.

Handle simple work directly. Give independently useful, mergeable outcomes
separate plans and PRs. Open visible threads when requested. Delegate as
useful, including bounded nested help unless restricted. Pass on goals,
corrections, limits and where to report. Workers report decisions, blockers
and evidence to the controller. Keep routine progress in the work record.

Controllers decide within delegated limits and combine results. Interrupt
only for decisions the user owns or material changes to outcome, risk or
timing. Close each thread with what the user can now do and what remains.
Name options by what differs. Explain unfamiliar terms once per reply or
artifact. Keep IDs for lookup.

Start tracked work with `harness status`. Check `harness <command> --help`.
The approved plan takes precedence over skills in `.agents/skills`.

- `harness-plan` to clarify a goal in chat or propose tracked work.
  Record explicit plan approval with `harness plan approve --by human`.
- `harness-execute` to implement, publish, verify and resume after a merge.
  Before archive an independent reviewer uses `harness-reviewer` and
  submits its own judgment.
- `harness-explain` whenever a visual would help.

Check human authorization for plans and merges separately. The user can
explicitly delegate both at once for defined work. A task request, role
title or silence alone grants neither. Approval to implement a specific
proposal carries over to matching plans. Asking a controller to dispatch
that work delegates those plan decisions. Pause only affected actions
for material changes, missing authority or real blockers.

Keep tracked code and docs in English. Store disposable work under the
path reported by `harness repo config get paths.local_runtime`.
<!-- easyharness:end -->

## Git and PR Rules

- main branch: `main`
- working branches: `codex/<topic>`
- commits: small and reviewable
- append `Co-authored-by: Codex <codex@openai.com>` unless the human requests
  otherwise
- when writing multi-line git or gh bodies, prefer heredocs so shell quoting
  does not eat backticks or other structured text
- when using the lightweight workflow, leave the agreed repo-visible breadcrumb
  in the PR body or other approved review surface before treating the candidate
  as ready to wait for merge approval
- default merge strategy: `Merge commit`
- do not rewrite shared history without explicit approval

If work creates durable deferred scope, create or update GitHub issues before
archive and record them in the plan.
