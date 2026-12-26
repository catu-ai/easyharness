# Independent review

On a clean committed candidate run `harness review start`. Send one independent
reviewer the returned handoff unchanged, including Review Focus, captured HEAD,
round, paths and repair context. Include a concise account of the original
request and corrections, the change and relevant evidence. Preserve distinctions
the plan may have lost. Keep private chat out of public artifacts.

The reviewer uses `harness-reviewer` and owns `harness review submit`. Only
its successful submission counts. Advisors report to the reviewer. Check
`harness status` afterward. If an unfinished round cannot complete, use
`harness review abort --round <id>` before starting a replacement.

Repair blocking findings, test and commit. Repeat `harness review start` for
the inferred linked delta. Use `--full` when scope, design or risk invalidates
prior coverage. If a history rewrite breaks ancestry with unresolved findings,
restore it or get an explicit human request for a replacement full review.
Carry the open findings into that handoff. Archive requires passing coverage
of the complete candidate.
