---
name: harness-explain
description: Illustrate a finding, plan, tradeoff or result at any stage. Use when asked for a visual or when a diagram, comparison or interactive HTML example would make the decision easier to understand.
metadata:
    easyharness-managed: "true"
    easyharness-version: dev
---

# Harness Explain

Give the takeaway in chat so the user can act without opening anything.
For a simple answer, stop there unless the user requested a visual.

Choose an example where the distinction matters. Trace a failure to its
cause, show the same input under competing proposals or compare the result
with the original goal. Put the cost or exception beside the gain. Let the
reader vary an assumption when that could change the conclusion.

Label proposals, simulations and observations where they appear. Ground
measurements in their source, units and conditions. Show missing data as
unknown. Keep the key comparison visible without interaction.

Use the host's inline visual support when available. For standalone output
or a text-only host, link a single HTML file under the runtime directory
from `harness repo config get paths.local_runtime`. Include only the data
needed. Embed styles and scripts so the file opens offline. Check the
rendered comparison and try the controls when possible. Keep it local unless
the user requests sharing. Explaining a change grants no approval to make it.
