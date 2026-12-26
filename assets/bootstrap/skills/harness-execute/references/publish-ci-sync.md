# Publish and verify

Push the archived commit. Open or update the PR. Record it with
`harness evidence submit --kind publish`, then run `harness evidence refresh`
for CI and sync. Follow `harness status` until evidence is current. For an
unsupported or unavailable check use `harness evidence submit --help` and
record manual evidence for that check. Tie local results to the tested tree.
Never turn absent checks into a hosted pass.

Resolve stale, failing, conflicted or ambiguous evidence before announcing
readiness. If a repair changes the candidate, reopen and restore coverage.
Check for drift again before merge.

## A one-minute PR

Open with what a reader can now do or what the evidence rules out. Identify
a proposal or docs-only change up front. Show the most revealing example,
before/after measurement or failure case with its conditions. Put costs,
exceptions and action the reader must take beside the claim they qualify.
Name both approaches in plain language so the comparison survives outside
the thread. Keep exact identifiers beside a description or in a source link.

Omit routine test and review checklists, file inventories and process logs.
Keep required repository details. If the PR is the lightweight breadcrumb,
include why this bounded change fits that path and why it is safe to merge.
