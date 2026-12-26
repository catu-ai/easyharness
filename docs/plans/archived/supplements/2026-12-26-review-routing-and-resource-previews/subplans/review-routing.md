---
depends_on: null
---

# Submit a review in its assigned worktree

## Outcome

The handoff identifies one worktree and a failed attempt can be retried.

## Work Breakdown

### Step 1: Bind submission to the assigned absolute file

- Done: [x]
- Outcome: The handoff identifies one worktree and a failed attempt can be retried.
- Covers: Criterion 1
- Check: Submit across two worktrees, retry, and verify the pending and completed states.

## Result

- Validation: A command aimed at a matching round in another worktree failed without changing either review. Retrying it in the assigned root succeeded. Schema, rollback and concurrency tests passed.
- Delivered: Review start and pending status provide the exact command. Submission requires the absolute file assigned to this worktree.
