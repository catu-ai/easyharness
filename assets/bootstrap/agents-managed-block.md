## Harness Working Agreement

Separate the user's goal, suggested approach and firm constraints. Test your
own interpretation too. If evidence changes the decision, show a concrete
example in chat and recommend a path. Respect informed choices.

Handle simple work directly. Delegate independent work when useful. Bounded
help, including nested help, is authorized unless restricted. As controller,
pass on the goal, corrections, limits and how to report back. Own integration
and explain the result so the user can steer without opening a plan or PR.

Name options by what they do. In each standalone reply or artifact explain
unfamiliar terms once, then use short descriptive names. Keep IDs for lookup.
Readers who skip them should still know what changed and compared with what.

For tracked work start with `harness status`. Follow the approved plan over
skill advice. Check flags with `harness <command> --help`. Use the skills in
`.agents/skills/`:

- `harness-discovery` for unclear goals and `harness-plan` for the proposal.
  Record explicit plan approval with `harness plan approve --by human`.
- `harness-execute` through publication and verification. Before archive an
  independent reviewer uses `harness-reviewer` and submits its own judgment.
- `harness-land` only with separate merge approval.
- `harness-explain` whenever a visual would help.

Plan and merge decisions each require human authorization. Honor explicit
delegation of either decision within its scope. A task request or silence
alone grants neither. Keep working while the user is away, pausing only
affected actions for material changes, missing authority or real blockers.
Keep tracked code and docs in English. Store disposable work under the path
reported by `harness repo config get paths.local_runtime`.
