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
The approved plan takes precedence over skills in `.agents/skills/`.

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
