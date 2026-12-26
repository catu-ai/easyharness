---
depends_on: null
---

# Keep control paths out of command results

## Outcome

Command results expose operational paths and keep control storage private.

## Work Breakdown

### Step 1: Trim lifecycle and abort results and update schemas

- Done: [x]
- Outcome: Command results expose operational paths and keep control storage private.
- Covers: Criterion 2
- Check: Inspect success results and diagnostics and check generated contracts.

## Result

- Validation: Lifecycle and abort tests passed, including a custom runtime, plan moves, preserved abort history and recovery. Generated schemas match.
- Delivered: Removed the pointer, state file and ledger paths from command results. Kept plan and reviewer paths and error details.
