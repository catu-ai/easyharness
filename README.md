# easyharness

Harnesses matter. Building one shouldn't be the project.

`easyharness` is a git-native, agent-first harness for human-steered,
agent-executed work. It packages repo-local instructions, plans, workflow
state, review, and archive paths into a thin system that coding agents can
actually follow, so humans can steer work without maintaining a heavy custom
harness from scratch.

The project is named `easyharness`. The CLI executable remains `harness`.

## Why easyharness

Long-running agent work gets fragile when plans, state, and rules live only in
chat history or ad hoc shell scripts. Agents lose coherence, humans end up
micromanaging implementation details, and the workflow becomes hard to inspect
or teach to the next run.

`easyharness` keeps the important parts of the workflow in the repository:

- repo-local instructions and skills that tell the agent how to work here
- git-tracked plans and durable summaries that survive context loss
- command-owned workflow state, review artifacts, and evidence under `.local/`

You can steer the work in [conversation](#how-humans-steer). The tracked plan
lets another agent pick it up without the chat history.

## Quickstart

Install `easyharness` with Homebrew:

```bash
brew tap catu-ai/tap
brew install easyharness
```

Bootstrap a repository:

```bash
cd /path/to/your-repo
harness repo init
```

The default Codex layout uses `AGENTS.md` and `.agents/skills/`. For a
Claude Code repository with its own instructions and skills, use

```bash
harness repo init --agent claude --instructions-file CLAUDE.md --skills-dir .claude/skills
```

Both commands install `harness-plan`, `harness-lead`, `harness-execute`,
`harness-reviewer` and `harness-explain`. They create `.harness/config.yaml`
if missing. If `CLAUDE.md` imports `@AGENTS.md` and `.claude/skills` links
to `.agents/skills`, run only the default command.

Upgrading the CLI leaves installed instructions and skills in place.
**Move personal files out of managed skill directories before refreshing**
or they may be deleted. Rerun the original command for each distinct
layout to refresh instructions and skills together, then restart the agent.
Refresh also removes retired managed skills.

Use `--dry-run` to list planned actions or preview the text changes with
`--diff` first. For custom targets, use `--file` for instructions and
`--dir` for the skills directory. Both previews leave files untouched.

```bash
harness repo instructions install --diff
harness repo skills install --diff
```

Replace `install` with `uninstall` to preview removal. Empty output on
success means the text already matches the requested state.

When you or the agent need the current workflow position, use:

```bash
harness status
```

Run this at the workspace root. If you run it or `harness repo init` in
`src/` below an existing workspace, the CLI shows the root and stops.
Change to that directory and retry. To give `src/` its own workspace,
run `harness repo init --here --dry-run` there, then remove `--dry-run`
to apply. A separate Git worktree never inherits the outer workspace.

The JSON result of `harness status` gives the current workflow position
in `state.current_node`, a short summary, and
`next_actions`. Your agent can use it to resume work and explain what needs
your attention.

## Stability

`easyharness` is evolving quickly, and breaking changes may happen between
releases.

That does not mean the human operator needs to track every internal workflow
detail by hand. The harness is designed so agents can recover the relevant
context from repo-local instructions, plans, workflow state, and skills, then
continue the work intentionally.

The product should keep evolving in the same direction:

- trust agents as collaborators by default
- reduce agent cognitive load
- prefer workflow clarity over pseudo-verification
- improve execution quality and legibility
- help humans steer the work without micromanaging it

When developing `easyharness` core itself, keep the system honest about that
trust boundary. Prefer lighter workflow cues that help agents stay on track
over anti-cheating or pseudo-verification mechanics that add ceremony without
creating a real trust surface.

## How Humans Steer

Start with the problem, even if you only have a guess at a solution.

> Our export times out. Can we double the timeout?

With `harness-plan`, the agent checks where the time goes. If the export
reads every row to return just ten, it can recommend a narrower query and
show which results must stay the same. If a service requires a longer
timeout, the agent keeps that requirement. You can stop at the answer
without creating a plan.

The agent handles simple work directly. For tracked changes it explains
the outcome and tradeoffs before you approve a plan.

> Take the lead. Keep the export streaming as we discussed. Give the fix
> and the search filter separate threads. You can approve their plans and
> merges. Tell me what ships and what remains.

With `harness-lead`, each independently mergeable change gets its
own owner, worktree, plan and PR. Prefer independent Codex threads or
Claude Code App sessions where authorized. A subagent can still help with
a bounded task like review. If a format change would break its only reader,
the writer and reader changes can share one coordinated plan and PR.

The lead carries earlier corrections into the brief and checks the result
against them. If a longer timeout was ruled out because it still loads every
row, that decision should reach both the implementer and the reviewer.
Workers bring decisions and evidence directly to the lead. You hear
about decisions only you can make and material changes to outcome, risk
or timing. The lead checks that the results work together and that
links still open after cleanup.

For sustained work, the lead keeps a disposable board per topic in the
main worktree’s configured runtime when permitted. The first entry in
`git worktree list --porcelain` identifies the main worktree in a non-bare
repository. Keep the next action and owner visible. Separate decisions
from tentative ideas and move durable constraints into tracked plans or
specs. A new lead can reconstruct the work from Git, PRs and current
assignments. Missing notes never imply approval. Ask only about unresolved
choices that affect the outcome.

Each thread closes with what changed, who benefits and what remains.
The PR summarizes the result and its limits. The archived plan summarizes
validation, with detailed evidence stored locally. Merging requires separate
approval. You can explicitly delegate the plan decision, the merge decision
or both for a particular task. The lead reviews each delegated step
and explains the decision.

Use `harness-execute` to resume after an interruption. If the PR has
merged, the agent verifies the merge, records it with `harness land`
if needed and finishes bookkeeping with `harness land complete`.

At any point you can ask for a visual comparison, such as “Show me how the
export would change.” The agent can also use `harness-explain` proactively
when a diagram or standalone HTML page makes the choice easier to see.

## Workflow Surface

The workflow centers on a few core ideas:

- tracked plans live under active and archived plan roots resolved with
  `harness repo config get paths.plans.active` and
  `harness repo config get paths.plans.archived`
- command-owned runtime state, reviews, and evidence live under the local
  runtime root resolved with `harness repo config get paths.local_runtime`
- the CLI reports one canonical `state.current_node`
- tracked steps are human-visible implementation and validation boundaries,
  not review gates; finalize review is the mandatory formal gate
- `workflow_profile: coordinated` lets one approved root candidate own flat
  agent-created subplans that can progress concurrently; the root remains the
  only approval, review, archive, publish, and land owner
- `harness status --plan <subplan-id-or-path>` shows one coordinated child
  without changing which plan owns the workflow
- finalize review uses one whole-candidate integrated reviewer with the fixed
  standard rubric and plan Review Focus; that reviewer may use bounded advisor
  subagents while retaining the sole judgment
- a narrow review repair extends the captured full-review Git coverage with a
  linked delta instead of forcing another full reread
- agents can use `harness help <topic>` for on-demand product guidance that
  does not belong in always-loaded repo instructions or skills
- agents use repo-local skills instead of reconstructing workflow from shell
  history

The root CLI currently ships:

- `harness plan template`
- `harness plan lint`
- `harness plan approve`
- `harness repo init`
- `harness repo skills install`
- `harness repo skills uninstall`
- `harness repo instructions install`
- `harness repo instructions uninstall`
- `harness repo config init`
- `harness repo config refresh`
- `harness repo config get <key>`
- `harness repo config list [prefix]`
- `harness execute start`
- `harness evidence submit`
- `harness evidence refresh`
- `harness status [--plan <subplan-id-or-path>]`
- `harness help [topic ...]`
- `harness review start [--full]`
- `harness review submit`
- `harness review abort --round <round-id>`
- `harness archive`
- `harness reopen --mode <finalize-fix|new-step>`
- `harness land --pr <url> [--commit <sha>]`
- `harness land complete`

The root CLI also exposes `harness --version` as a JSON-first binary identity
probe. Release binaries keep that payload concise for consumers, while dev
binaries may expose extra debug-oriented fields such as the resolved binary
path.

## Releases

`easyharness` ships through GitHub Releases and a dedicated Homebrew tap.
Supported release targets are:

- `darwin/amd64`
- `darwin/arm64`
- `linux/amd64`
- `linux/arm64`

Typical verification flow:

- macOS: `shasum -a 256 -c SHA256SUMS`
- Linux: `sha256sum -c SHA256SUMS`

To inspect a release archive directly:

```bash
unzip easyharness_<version>_<goos>_<goarch>.zip
cd easyharness_<version>_<goos>_<goarch>
./harness --version
./harness --help
```

`./harness --version` now returns JSON. For release binaries, expect the core
identity fields such as `version`, `mode`, and `commit`, with optional extra
metadata such as `go_version` or `build_time` when the binary can report them.

Maintainers normally cut releases from a dedicated release PR that updates the
root `VERSION` file plus any related release docs. An explicitly approved RC
plan may combine a coherent feature slice and prerelease bump when immediate
dogfood is the release goal. `VERSION` stores the unprefixed release version
such as `0.0.0`; after that PR merges to `main`, automation creates the matching
`v*` tag and dispatches the `Release` workflow, which publishes the release
assets for that tag and updates the Homebrew formula when the tap token is
configured. See [Releasing](docs/releasing.md) for the full policy and checks.

## For Contributors

This repository is developed primarily through agents.

When changing `easyharness` itself, keep the framework trust-based and
agent-first. New prompts, commands, or workflow surfaces should make the agent
easier to guide and less likely to drift, not turn the core harness into an
identity-verification system or a pile of extra ceremony.

Repo-specific operating guidance lives in [AGENTS.md](./AGENTS.md). Detailed
local development and maintainer setup lives in
[docs/development.md](./docs/development.md). Durable CLI and workflow
contracts live in [docs/specs/index.md](./docs/specs/index.md), and the
checked-in schema registry lives in [schema/index.json](./schema/index.json).

## Background

These essays are good context for why harnesses matter and why
`easyharness` exists:

- [Harness design for long-running apps](https://www.anthropic.com/engineering/harness-design-long-running-apps)
- [Harness engineering: leveraging Codex in an agent-first world](https://openai.com/index/harness-engineering/)
