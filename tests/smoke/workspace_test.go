package smoke_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/catu-ai/easyharness/internal/contracts"
	"github.com/catu-ai/easyharness/internal/runstate"
	"github.com/catu-ai/easyharness/tests/support"
)

func TestWorkspaceSubdirectory(t *testing.T) {
	w := support.NewWorkspace(t)
	support.RequireSuccess(t, support.Run(t, w.Root, "repo", "init"))
	src := w.Path("src")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(w.Root)
	if err != nil {
		t.Fatal(err)
	}

	// Explicit file paths, help and user installations work from any directory.
	const plan = "docs/plans/active/2026-12-26-workspace.md"
	support.RequireSuccess(t, support.Run(t, src, "plan", "template", "--size", "S", "--output", "../"+plan))
	support.RequireSuccess(t, support.Run(t, src, "plan", "lint", w.Path(plan)))
	t.Setenv("CODEX_HOME", w.Path("user"))
	support.RequireSuccess(t, support.Run(t, src, "repo", "instructions", "install", "--scope", "user"))
	support.RequireFileExists(t, w.Path("user/AGENTS.md"))

	result := support.Run(t, src, "status")
	support.RequireExitCode(t, result, 1)
	status := support.RequireJSONResult[contracts.StatusResult](t, result)
	if status.OK || status.State.CurrentNode == "idle" || status.Artifacts == nil || status.Artifacts.ProjectRoot != root || len(status.NextAction) == 0 {
		t.Fatalf("expected guidance back to %s, got %s", root, result.Stdout)
	}
	for _, args := range [][]string{{"repo", "init", "--dry-run"}, {"repo", "init"}} {
		result := support.Run(t, src, args...)
		support.RequireExitCode(t, result, 1)
		payload := support.RequireJSONResult[contracts.BootstrapResult](t, result)
		if payload.OK || len(payload.Actions) != 0 || len(payload.NextAction) == 0 {
			t.Fatalf("unexpected bootstrap actions: %s", result.Stdout)
		}
		support.RequireContains(t, payload.NextAction[0].Description, root)
		support.RequireContains(t, result.Stdout, "--here")
	}
	if entries, err := os.ReadDir(src); err != nil || len(entries) != 0 {
		t.Fatalf("expected untouched subdirectory, got %v, %v", entries, err)
	}

	help := support.Run(t, src, "repo", "init", "--help")
	support.RequireSuccess(t, help)
	support.RequireContains(t, help.CombinedOutput(), "--here")
	support.RequireSuccess(t, support.Run(t, src, "repo", "init", "--here", "--dry-run"))
	support.RequireFileMissing(t, w.Path("src/AGENTS.md"))
	support.RequireFileMissing(t, w.Path("src/.harness"))
	support.RequireSuccess(t, support.Run(t, src, "repo", "init", "--here"))
	support.RequireFileExists(t, w.Path("src/AGENTS.md"))
	support.RequireFileExists(t, w.Path("src/.harness/config.yaml"))
	support.RequireSuccess(t, support.Run(t, src, "repo", "init"))
	for dir, want := range map[string]string{src: "idle", w.Root: "plan"} {
		result := support.Run(t, dir, "status")
		support.RequireSuccess(t, result)
		if got := support.RequireJSONResult[statusResult](t, result).State.CurrentNode; got != want {
			t.Fatalf("status in %s: got %q, want %q", dir, got, want)
		}
	}
}

func TestWorkspaceNestedConfigOnly(t *testing.T) {
	w := support.NewWorkspace(t)
	w.WriteFile(t, ".harness/config.yaml", []byte("version: 1\n"))
	w.WriteFile(t, "src/main.go", nil)
	src := w.Path("src")
	support.RequireSuccess(t, support.Run(t, src, "repo", "config", "init", "--here", "--dry-run"))
	support.RequireFileMissing(t, w.Path("src/.harness"))
	support.RequireSuccess(t, support.Run(t, src, "repo", "config", "init", "--here"))
	support.RequireFileExists(t, w.Path("src/.harness/config.yaml"))
	support.RequireFileMissing(t, w.Path("src/AGENTS.md"))
}

func TestWorkspaceRetryInConfigFreeChild(t *testing.T) {
	w := support.NewWorkspace(t)
	w.WriteFile(t, ".harness/config.yaml", []byte("version: 1\n"))
	checkWorkspaceRetry(t, w, "child/", "docs/plans/active/", "docs/plans/archived/")
}

func TestWorkspaceRetryWithConfiguredRuntimeBelowRoot(t *testing.T) {
	w := support.NewWorkspace(t)
	w.WriteFile(t, ".harness/config.yaml", []byte(`version: 1
paths:
  plans:
    active: work/open
    archived: work/done
  local_runtime: work/.local/harness
`))
	checkWorkspaceRetry(t, w, "", "work/open/", "work/done/")
}

func checkWorkspaceRetry(t *testing.T, w *support.Workspace, prefix, activeDir, archivedDir string) {
	t.Helper()
	const name = "2026-12-26-local.md"
	active, archived := activeDir+name, archivedDir+name
	owner := w.Path(prefix)
	w.WriteFile(t, prefix+"src/main.go", nil)
	support.RequireSuccess(t, support.Run(t, owner, "plan", "template", "--size", "S", "--output", active))

	checkRetry := func(want string) {
		t.Helper()
		rejected := support.Run(t, w.Path(prefix+"src"), "status")
		support.RequireExitCode(t, rejected, 1)
		result := support.RequireJSONResult[contracts.StatusResult](t, rejected)
		if result.Artifacts == nil || result.Artifacts.ProjectRoot == "" {
			t.Fatalf("no workspace to retry: %s", rejected.Stdout)
		}
		retry := support.Run(t, result.Artifacts.ProjectRoot, "status")
		support.RequireSuccess(t, retry)
		if node := support.RequireJSONResult[statusResult](t, retry).State.CurrentNode; node != want {
			t.Fatalf("retry returned %s, want %s: %s", node, want, retry.Stdout)
		}
	}
	checkRetry("plan")
	support.RequireSuccess(t, support.Run(t, owner, "plan", "approve", "--by", "human"))
	support.RequireSuccess(t, support.Run(t, owner, "execute", "start"))
	checkRetry("execution/step-1/implement")

	path := w.Path(prefix + active)
	support.CheckAllAcceptanceCriteria(t, path)
	support.CompleteStep(t, path, 1)
	support.CompleteStep(t, path, 2)
	support.CompleteCloseout(t, path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	data = append(data, "\n- Archived At: 2026-12-27T00:00:00Z\n- Revision: 1\n"...)
	archivedPath := w.WriteFile(t, prefix+archived, data)
	if _, err := runstate.SaveCurrentPlan(owner, archived); err != nil {
		t.Fatal(err)
	}
	checkRetry("execution/finalize/publish")
	support.RequireSuccess(t, support.Run(t, owner, "plan", "lint", archivedPath))
}
