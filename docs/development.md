# Development

This repository is developed primarily through agents. For repo-specific
operating rules, start with [AGENTS.md](../AGENTS.md). This document keeps the
longer local setup and maintainer details that do not belong on the root
README.

## Local Harness Setup

Use the Go toolchain recorded in `go.mod`, currently `go 1.25.0`. Run
`go build ./...` to check the build, or use the development installer to
build a repo-local binary and expose `harness` as a direct command.

```bash
scripts/install-dev-harness
```

By default the installer:

- builds the binary at `.local/bin/harness`
- installs a small worktree-aware `harness` wrapper in a user-local bin dir
- uses `~/.local/bin` by default
- keeps parallel worktrees isolated by dispatching to the current worktree's
  `.local/bin/harness`
- dispatches outside easyharness source trees to a stable `harness` already on
  `PATH`, such as a Homebrew install

Useful options:

```bash
scripts/install-dev-harness --help
scripts/install-dev-harness --install-dir "$HOME/.local/bin"
scripts/install-dev-harness --force
```

Development installs expect `~/.local/bin` to be on `PATH` so the wrapper can
be called directly:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Inside any easyharness source tree, the wrapper still dispatches to that
checkout's local `.local/bin/harness` and does not silently fall back to a
stable Homebrew or other PATH-installed binary.

Outside easyharness source trees, the wrapper expects a stable `harness`
installation to already be available on `PATH`. The normal release path is the
Homebrew install shown in the root [`README.md`](../README.md).

Verify the command is available:

```bash
command -v harness
harness --help
harness --version
```

`harness --version` returns JSON build metadata. In a dev install it may
include extra debug-oriented fields such as the resolved binary `path`.

After changing Go CLI code, rerun `scripts/install-dev-harness` so the direct
`harness` command stays in sync with the working tree.

## Validation

To try workflow changes with fresh agents, pick a relevant
[behavior case](./testing/agent-behavior.md).

For routine local development validation, run:

```bash
scripts/validate
```

This runs `go test ./...`, including package tests, ordinary smoke tests,
release script and namespace checks, end-to-end workflows, and resilience
tests.

For release-ready validation, including `VERSION` PRs and any release PR before
merge, run:

```bash
scripts/validate-release
```

That profile includes ordinary development validation and then runs the
purpose-tagged installer and release archive smoke suites.

## Bootstrap Asset Editing

This repository dogfoods the same repo resource assets that
`harness repo init` and the granular repo resource commands package for other
repositories.

Edit `assets/bootstrap/` when changing the harness-managed skill pack or the
managed `AGENTS.md` block content. Treat `.agents/skills/` in this repository
as tracked materialized output from `assets/bootstrap/`, not as a hand-edited
source tree.

In this repository, `harness-*` skills are the easyharness-managed skill pack
and belong in `assets/bootstrap/`. Other skill names are repo-owned local
development skills. Keep those user-owned under `.agents/skills/`, do not add
`easyharness-managed` metadata to them, and do not use bootstrap sync as their
source of truth unless the repository later decides to ship them as part of the
managed pack.

After editing `assets/bootstrap/`, refresh the generated outputs with:

```bash
scripts/sync-bootstrap-assets
scripts/sync-bootstrap-assets --check
```

If the installer reports that `harness` still resolves to a different binary,
either install into an earlier directory with `--install-dir` or move the
chosen install directory earlier in `PATH`.

## GitHub Issue Triage

Use the repo-local `issue-triage` skill when reviewing or sweeping this
repository's GitHub backlog. [docs/issue-triage.md](./issue-triage.md) remains
only a thin discovery note; the self-contained triage rules live in the skill
package itself. Leave a short rationale comment whenever an issue is first
triaged or its triage state changes so later sweeps can understand why the
earlier decision was made.
