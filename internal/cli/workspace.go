package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/catu-ai/easyharness/internal/repoconfig"
	"github.com/catu-ai/easyharness/internal/runstate"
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
	for dir := start; ; dir = filepath.Dir(dir) {
		found, err := hasWorkspace(dir)
		if err != nil {
			return "", err
		}
		if found && dir != start {
			return dir, fmt.Errorf("Change directory to the workspace root %q and retry.", dir)
		}
		if found || filepath.Dir(dir) == dir {
			break
		}
		// Both a checkout's .git directory and a linked worktree's .git
		// file end the search. Neither chooses a workspace on its own.
		_, err = os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return "", err
		}
	}
	return cwd, nil
}

func hasWorkspace(dir string) (bool, error) {
	if _, err := os.Lstat(filepath.Join(dir, repoconfig.File)); !missingMarker(err) {
		return err == nil, err
	}
	if _, err := os.Lstat(runstate.CurrentPlanPath(dir)); !missingMarker(err) {
		return err == nil, err
	}
	entries, err := os.ReadDir(filepath.Join(dir, repoconfig.DefaultActivePlansRoot))
	if err != nil && !missingMarker(err) {
		return false, err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			return true, nil
		}
	}
	return false, nil
}

func missingMarker(err error) bool {
	return os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR)
}

func (a *App) requireWorkspace() (string, bool) {
	dir, err := a.workspaceDir()
	if err != nil {
		fmt.Fprintf(a.Stderr, "resolve working directory: %v\n", err)
	}
	return dir, err == nil
}

func (a *App) repoDir(explicitTarget bool) (string, error) {
	if explicitTarget {
		return a.Getwd()
	}
	return a.workspaceDir()
}
