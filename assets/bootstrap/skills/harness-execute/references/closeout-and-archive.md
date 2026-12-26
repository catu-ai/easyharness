# Closeout and archive

Check `harness status` for blockers. Confirm all acceptance criteria, steps
and coordinated Results are complete and independent review covers the tip.
Replace Closeout placeholders with what was delivered, meaningful checks,
review and repairs, gaps and concrete issue references for deferred work.
Use `- None.` under Deferred Items when there is no commitment.

Keep durable behavior in code, tests or docs. Limit post-review edits to
permitted Closeout updates. Run `harness plan lint <plan-path>`, then
`harness archive`. Commit the archive move before publishing.

If the archived candidate needs edits, use
`harness reopen --mode finalize-fix|new-step` and restore review coverage.
For new work add an unfinished step, or add or reopen a coordinated child.
