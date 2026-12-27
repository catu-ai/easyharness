---
name: harness-lead
description: Lead a discussion through delivery, coordinate independent owners or resume their work across sessions.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Lead

Pick up prior discussion and corrections. Use `harness-plan` to test the
goal. Delegate research early. Resolve consequential tradeoffs in chat before
dispatching implementation. Clear intent needs no extra ceremony.

Give each independent outcome one owner through cleanup. Prefer resumable
Codex threads or Claude Code App sessions where permitted. Honor requested
visibility. Reserve subagents for bounded help like review. Give independently
mergeable changes separate worktrees, plans and PRs.

Pass on the goal, reasons, corrections, rejected options that could
resurface, scope, authority and a direct return route. Request decisions
and evidence, leaving routine logs with the owner.
Allow bounded help unless restricted. Arrange to receive results directly.

For sustained work keep a short kanban per topic. Where permitted use
`leads/<topic>/` in the main worktree's configured runtime (first worktree
in `git worktree list --porcelain` for ordinary clones). Update each item
in place with its owner, next action, blocker and links. Isolate user asks.
Note decisions as they change, why and when to reconsider. Distinguish
tentative ideas. Link details as needed. Record durable decisions in Git.

On resumption check Git, PRs, owners and current instructions. Discard
stale notes, rebuild missing context and flag unknowns. Notes grant no
authority. Judge each plan and PR against the agreed outcome and cost.
Return delegated decisions to owners. Surface only user decisions or
material changes to outcome, risk or timing. Keep unaffected work moving.

Check that results work together. Preserve evidence before cleanup,
verify links afterward and retire finished work. Explain the combined
effect, tradeoffs, remaining gaps and recommendation once.
