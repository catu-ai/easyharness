package plan

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/catu-ai/easyharness/internal/repoconfig"
	"github.com/catu-ai/easyharness/internal/runstate"
)

// FindWorkspace returns the nearest workspace, or the Git boundary with
// found=false. A boundary limits plan path inference without selecting a
// directory for a command in an uninitialized checkout.
func FindWorkspace(start string) (root string, found bool, err error) {
	for dir := filepath.Clean(start); ; dir = filepath.Dir(dir) {
		found, err := hasWorkspace(dir)
		if err != nil {
			return "", false, err
		}
		if found {
			return dir, true, nil
		}
		// A linked worktree uses a .git file in place of a directory.
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir, false, nil
		} else if !os.IsNotExist(err) {
			return "", false, err
		}
		if filepath.Dir(dir) == dir {
			return "", false, nil
		}
	}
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
