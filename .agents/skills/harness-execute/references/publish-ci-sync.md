# Publish and verify

Push the archived commit. Open or update the PR. Record it with
`harness evidence submit --kind publish`, then run `harness evidence refresh`
for CI and sync. Follow `harness status` until evidence is current. For an
unsupported or unavailable check use `harness evidence submit --help` and
record manual evidence for that check. Tie local results to the tested tree.
Never turn absent checks into a hosted pass.

Resolve stale, failing, conflicted or ambiguous evidence before announcing
readiness. If a repair changes the candidate, reopen and restore coverage.

## A one-minute PR

Open with the user outcome or what the evidence rules out. Identify
proposals and docs-only changes up front. Give one revealing example,
measurement or failure case with conditions. Put costs, exceptions and
required action beside the claim. Name both approaches plainly. Pair
identifiers with descriptions or source links.

Skip routine checklists, inventories and logs. Keep required repo details.
For a lightweight PR breadcrumb explain eligibility and merge safety.
