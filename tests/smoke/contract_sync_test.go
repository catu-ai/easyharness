package smoke_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/tests/support"
)

func TestSyncContractArtifactsCheckPassesForCurrentRepo(t *testing.T) {
	repoRoot := support.RepoRoot(t)
	result := support.RunCommand(t, repoRoot, nil, filepath.Join(repoRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode != 0 {
		t.Fatalf("sync-contract-artifacts --check exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "Contract schemas are in sync.") {
		t.Fatalf("unexpected check output:\n%s", result.CombinedOutput())
	}
}

func TestSyncContractArtifactsCheckIgnoresUnreadableRuntimeDirs(t *testing.T) {
	cloneRoot := copyContractSyncFixture(t)

	transientDir := filepath.Join(cloneRoot, ".local", "harness", "plans")
	if err := os.MkdirAll(transientDir, 0o755); err != nil {
		t.Fatalf("mkdir runtime dir: %v", err)
	}
	if err := os.Chmod(transientDir, 0); err != nil {
		t.Fatalf("chmod runtime dir: %v", err)
	}
	defer func() {
		if err := os.Chmod(transientDir, 0o755); err != nil && !os.IsNotExist(err) {
			t.Fatalf("restore runtime dir permissions: %v", err)
		}
	}()

	result := support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode != 0 {
		t.Fatalf("sync-contract-artifacts --check should ignore unreadable runtime dirs, exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "Contract schemas are in sync.") {
		t.Fatalf("unexpected check output:\n%s", result.CombinedOutput())
	}
}

func TestSyncContractArtifactsCheckFailsOnStaleGeneratedFiles(t *testing.T) {
	cloneRoot := copyContractSyncFixture(t)

	stalePath := filepath.Join(cloneRoot, "schema", "index.json")
	if err := os.WriteFile(stalePath, []byte("{\"stale\":true}\n"), 0o644); err != nil {
		t.Fatalf("write stale schema: %v", err)
	}

	result := support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode == 0 {
		t.Fatalf("expected stale generated file check to fail:\n%s", result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "stale generated file") {
		t.Fatalf("expected stale-file error, got:\n%s", result.CombinedOutput())
	}

	result = support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"))
	if result.ExitCode != 0 {
		t.Fatalf("sync-contract-artifacts repair run exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}

	result = support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode != 0 {
		t.Fatalf("post-repair sync-contract-artifacts --check exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "Contract schemas are in sync.") {
		t.Fatalf("unexpected post-repair check output:\n%s", result.CombinedOutput())
	}
}

func TestSyncContractArtifactsCheckFailsOnDeprecatedGeneratedDocs(t *testing.T) {
	cloneRoot := copyContractSyncFixture(t)

	stalePath := filepath.Join(cloneRoot, "docs", "reference", "contracts", "README.md")
	if err := os.MkdirAll(filepath.Dir(stalePath), 0o755); err != nil {
		t.Fatalf("mkdir stale docs dir: %v", err)
	}
	if err := os.WriteFile(stalePath, []byte("# stale generated docs\n"), 0o644); err != nil {
		t.Fatalf("write stale docs: %v", err)
	}

	result := support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode == 0 {
		t.Fatalf("expected deprecated generated docs check to fail:\n%s", result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "unexpected generated file") {
		t.Fatalf("expected unexpected-file error, got:\n%s", result.CombinedOutput())
	}

	result = support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"))
	if result.ExitCode != 0 {
		t.Fatalf("sync-contract-artifacts cleanup run exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}

	result = support.RunCommand(t, cloneRoot, nil, filepath.Join(cloneRoot, "scripts", "sync-contract-artifacts"), "--check")
	if result.ExitCode != 0 {
		t.Fatalf("post-repair sync-contract-artifacts --check exited with code %d\n%s", result.ExitCode, result.CombinedOutput())
	}
	if !strings.Contains(result.CombinedOutput(), "Contract schemas are in sync.") {
		t.Fatalf("unexpected post-repair check output:\n%s", result.CombinedOutput())
	}

	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Fatalf("expected deprecated generated docs to be removed, got err=%v", err)
	}
}

func copyContractSyncFixture(t *testing.T) string {
	t.Helper()

	src, dst := support.RepoRoot(t), t.TempDir()
	for _, rel := range []string{
		"go.mod",
		"go.sum",
		"cmd/contract-sync",
		"internal/contracts",
		"internal/contractsync",
		"internal/inputschema/generated_schemas.go",
		"schema",
		"scripts/sync-contract-artifacts",
	} {
		support.CopyPath(t, filepath.Join(src, rel), filepath.Join(dst, rel))
	}
	return dst
}
