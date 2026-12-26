package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/catu-ai/easyharness/internal/cli"
	"github.com/catu-ai/easyharness/internal/status"
)

func TestWorkspaceBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, marker, wantRoot string
	}{
		{"invalid nested config", ".harness/config.yaml", "child"},
		{"default active plan", "docs/plans/active/plan.md", "child"},
		{"default pointer", ".local/harness/current-plan.json", "child"},
		{"empty active directory", "docs/plans/active/.gitkeep", "."},
		{"unrelated instructions", "AGENTS.md", "."},
		{"uninitialized checkout", ".git/HEAD", ""},
		{"uninitialized linked worktree", ".git", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			writeCLIRepoConfig(t, root, "version: 1\n")
			src := filepath.Join(root, "child", "src")
			marker := filepath.Join(root, "child", tc.marker)
			for _, dir := range []string{src, filepath.Dir(marker)} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(marker, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			app := cli.New(&out, &stderr)
			app.Getwd = func() (string, error) { return src, nil }
			code := app.Run([]string{"status"})
			var result status.Result
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatalf("parse status: %v, stderr: %s", err, &stderr)
			}
			if tc.wantRoot == "" {
				if code != 0 || result.State.CurrentNode != "idle" {
					t.Fatalf("crossed Git boundary: %s", &out)
				}
				runResource(t, src, 0, "config", "init")
				if _, err := os.Stat(filepath.Join(src, ".harness/config.yaml")); err != nil {
					t.Fatalf("expected config under src: %v", err)
				}
				return
			}
			if code != 1 || result.Artifacts == nil || result.Artifacts.ProjectRoot != filepath.Join(root, tc.wantRoot) {
				t.Fatalf("wrong workspace: %s", &out)
			}
		})
	}
}

func TestWorkspaceCommandsStopBeforeUsingRelativePaths(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeCLIRepoConfig(t, root, "version: 1\n")
	src := filepath.Join(root, "src")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	// The shell may preserve an alias outside the owning worktree as PWD.
	alias := filepath.Join(t.TempDir(), "source")
	if err := os.Symlink(src, alias); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"repo", "config", "get", "paths.plans.active"},
		{"repo", "config", "refresh", "--diff"},
		{"repo", "config", "init"},
		{"repo", "instructions", "install", "--file", "custom.md"},
		{"repo", "skills", "install", "--diff"},
		{"plan", "approve", "--by", "human"},
		{"review", "start"},
		{"evidence", "submit", "--kind", "ci", "--input", "missing.json"},
		{"land", "complete"},
	} {
		var output bytes.Buffer
		app := cli.New(&output, &output)
		app.Getwd = func() (string, error) { return alias, nil }
		if code := app.Run(args); code != 1 || !strings.Contains(output.String(), root) {
			t.Fatalf("%v: expected guidance back to %s, got %d: %s", args, root, code, &output)
		}
	}
	if entries, err := os.ReadDir(src); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected changes: %v, %v", entries, err)
	}
}
