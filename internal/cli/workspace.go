package cli

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/catu-ai/easyharness/internal/contracts"
	"github.com/catu-ai/easyharness/internal/plan"
)

// workspaceDir preserves the caller's paths. A parent root is returned only
// with an error so callers can point to it without acting there.
func (a *App) workspaceDir() (string, error) {
	cwd, err := a.Getwd()
	if err != nil {
		return "", err
	}
	// A logical PWD can enter another worktree through a symlink.
	start, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	root, found, err := plan.FindWorkspace(start)
	if err != nil {
		return "", err
	}
	if found && root != start {
		return root, fmt.Errorf("Change directory to the workspace root %q and retry.", root)
	}
	return cwd, nil
}

func (a *App) requireWorkspace(fs *flag.FlagSet) (string, bool) {
	dir, err := a.workspaceDir()
	if err == nil {
		return dir, true
	}
	command := strings.TrimPrefix(fs.Name(), "harness ")
	if dir == "" || command == "repo config get" || command == "repo config list" {
		fmt.Fprintf(a.Stderr, "resolve working directory: %v\n", err)
		return "", false
	}
	const summary = "Run this command from the workspace root."
	next := []contracts.NextAction{{Description: err.Error()}}
	issues := []contracts.ErrorDetail{{Path: "workspace", Message: err.Error()}}
	switch command {
	case "status":
		a.writeJSONResult(contracts.StatusResult{Command: command, Summary: summary, NextAction: next, Errors: issues,
			Artifacts: &contracts.StatusArtifacts{ProjectRoot: dir}})
	case "review start":
		a.writeJSONResult(contracts.ReviewStartResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	case "review submit":
		a.writeJSONResult(contracts.ReviewSubmitResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	case "review abort":
		a.writeJSONResult(contracts.ReviewAbortResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	case "evidence submit":
		a.writeJSONResult(contracts.EvidenceSubmitResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	case "evidence refresh":
		a.writeJSONResult(contracts.EvidenceRefreshResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	default:
		a.writeJSONResult(contracts.LifecycleResult{Command: command, Summary: summary, NextAction: next, Errors: issues})
	}
	return "", false
}

func (a *App) repoDir(explicitTarget bool) (string, error) {
	if explicitTarget {
		return a.Getwd()
	}
	return a.workspaceDir()
}
