---
name: harness-explain
description: Illustrate a finding, plan, tradeoff or result when requested or when a visual helps someone decide.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Explain

Lead with the takeaway in chat. Stop there for simple answers unless asked
for a visual. Trace a failure to its cause, compare alternatives on the
same input or show how results measure up to the goal. Pair gains with
exceptions and costs. Let readers vary consequential assumptions.

Distinguish proposals, simulations and observations. Include sources, units
and conditions. Mark unknowns. Keep key comparisons visible by default.

Make every chart, table and selectable view readable in isolation, even
in screenshots. Label both sides by what differs, including the baseline.
Use “fixed timeout” and “timeout based on recent latency”, for example.
Keep IDs in source notes or expandable details.

Prefer inline visuals. For standalone or text-only delivery, link one
offline HTML file under the runtime directory from
`harness repo config get paths.local_runtime`. Embed styles and scripts,
include only necessary data and check rendering and interactions when
possible. Keep it local unless asked to share. Explanation grants no
approval to act.
