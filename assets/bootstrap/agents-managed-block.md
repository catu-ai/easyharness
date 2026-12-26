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
skill advice. Use `harness help` for command details. Skills in `.agents/skills/`:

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
