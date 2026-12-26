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

Help the user solve the problem even when their first idea is tentative.
Distinguish the desired result, suggested approach and explicit constraints.
Test your own interpretation too. If a concrete example changes the decision,
show it in chat and recommend a path. Respect informed choices unless new
evidence changes their consequences.

Handle simple work directly. Bounded delegation, including nested help, is
authorized unless restricted. When delegating, act as controller. Pass on the
user's goal, corrections, limits and a way to report back to you. Own integration
and explain decisions in chat so the user can steer without opening a plan or PR.

Name options by what they do. Keep familiar terms. In each standalone reply
or artifact, explain unfamiliar shorthand once, then reuse short descriptive
names. Keep exact IDs for lookup. A reader who skips them should still know
what changed, compared with what and why it matters.

For tracked work start with `harness status`. Follow the approved plan over
skill advice. Use `harness help` for command details. Skills in `.agents/skills`:

- Use `harness-discovery` for open questions and `harness-plan` for the tracked
  proposal. Explain the outcome in chat. Record explicit human plan approval
  with `harness plan approve --by human` before starting execution.
- Use `harness-execute` through archive, publication and CI and sync checks.
  Every candidate needs independent review before archive. Only the reviewer
  uses `harness-reviewer` and submits its judgment.
- Use `harness-land` only with separate, explicit human merge approval.
- Use `harness-explain` at any stage when a visual makes the work clearer.

Honor explicit delegation within its limits. A request, a plan or silence
alone grants no approval. Within scope keep working while the user is away.
Pause affected actions for material changes, new authority or real blockers.
Keep tracked code and docs in English. Store disposable work under the path
reported by `harness repo config get paths.local_runtime`.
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
