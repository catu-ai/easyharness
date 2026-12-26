---
depends_on: null
---

# Preview managed text changes without writes

## Outcome

All four resource commands can show their exact text edits without writing.

## Work Breakdown

### Step 1: Render a plain unified diff from the planned operations

- Done: [x]
- Outcome: All four resource commands can show their exact text edits without writing.
- Covers: Criterion 3
- Check: Compare previews with applied edits and check conflicts, no-ops and obstructions.

## Result

- Validation: All four commands matched git apply on disposable copies. A one-line change in a 486-line file gave 11 lines of output. Tests covered separate edits, links, obstructions, stale empty files and no-ops.
- Delivered: Instructions and skills support read-only --diff using the same plan as apply. Dry runs keep their JSON action list.
