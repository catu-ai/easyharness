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

`harness repo init` installs the managed `AGENTS.md` block and repo-local
`.agents/skills/` pack, and creates the tracked `.harness/config.yaml`
manifest when it is missing. After running it, restart your coding agent so it
picks up the new instructions and skills cleanly. In practice, that is the
point where the repository starts telling the agent what it needs to know.

When you or the agent need the current workflow position, use:

```bash
harness status
```

When a human wants the machine-local dashboard home, use:

```bash
harness dashboard
```

`harness dashboard` starts the local harness dashboard and lands on the
watchlist home at `/dashboard`. The home page prioritizes actionable
workspaces by lifecycle state before falling back to watchlist recency inside
each state. The UI stays workflow-safe: its dashboard-local write actions are
explicit `Unwatch` operations, including per-workspace unwatch and bulk
unwatch for missing or invalid workspace records. These actions only remove
machine-local watchlist membership and do not mutate tracked workflow state.

When a human wants to open the current repository directly in the same UI
family, use:

```bash
harness ui
```

`harness ui` remains the compatibility entrypoint for the current repository.
It starts the same local harness surface, ensures the current workspace is
present in the machine-local watchlist, and opens that workspace detail route
directly.

Machine-local easyharness watchlist data defaults under `~/.easyharness`. Set
`EASYHARNESS_HOME` to override that root when you want `watchlist.json` to
live somewhere else on the current machine. Absolute values are used as-is;
relative values are anchored under your home directory, and escaping relative
paths such as `../escape` are rejected.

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

During discovery the agent checks where the time goes. If the export reads
every row to return just ten, it can recommend a narrower query and show
which results must stay the same. If an external service requires a longer
timeout, the agent keeps that requirement.

Before you approve the tracked plan, the agent explains the expected outcome
and tradeoffs in chat. It can handle a small task directly or act as the
controller, delegating independent work and integrating the results. Within
the approved scope, it can keep working while you are away.

After independent review, archive and publication, the agent explains what
changed, any surprises and what still needs your decision. The PR gives a
short account of the result and its limits. The archived plan summarizes
validation, with detailed evidence stored locally. Merging requires separate
approval.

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
- `harness status --plan <subplan-id-or-path>` focuses one coordinated child;
  the dashboard and UI continue to guarantee only the existing single-plan
  experience, with coordinated visualization deferred
- finalize review uses one whole-candidate integrated reviewer with the fixed
  standard rubric and plan Review Focus; that reviewer may use bounded advisor
  subagents while retaining the sole judgment
- a narrow review repair extends the captured full-review Git coverage with a
  linked delta instead of forcing another full reread
- agents can use `harness help <topic>` for on-demand product guidance that
  does not belong in always-loaded repo instructions or skills
- `harness dashboard` is the built-in machine-local home for watched workspaces
- `harness ui` opens the current repository in that same dashboard-owned UI family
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
- `harness dashboard`
- `harness ui`
- `harness review start`
- `harness review submit`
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
