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
	var implicit string
	for dir := filepath.Clean(start); ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, repoconfig.File)); err == nil {
			if implicit != "" && !ownsDefaultPaths(dir, implicit) {
				return implicit, true, nil
			}
			return dir, true, nil
		} else if !missingMarker(err) {
			return "", false, err
		}
		if implicit == "" {
			if present, err := hasDefaultState(dir); err != nil {
				return "", false, err
			} else if present {
				implicit = dir
			}
		}

		// A linked worktree uses a .git file in place of a directory.
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		if err != nil && !os.IsNotExist(err) {
			return "", false, err
		}
		if err == nil || filepath.Dir(dir) == dir {
			if implicit != "" {
				return implicit, true, nil
			}
			if err == nil {
				return dir, false, nil
			}
			return "", false, nil
		}
	}
}

// For example, a configured runtime at work/.local/harness belongs to
// the parent even after execute start writes the first pointer inside it.
func ownsDefaultPaths(root, child string) bool {
	layout := pathsForWorkdir(root)
	active := filepath.Join(child, repoconfig.DefaultActivePlansRoot)
	return layout.localRuntimeRoot == filepath.Join(child, repoconfig.DefaultLocalRuntimeRoot) ||
		layout.activePlansRoot == active || layout.archivedPlansRoot == active
}

func hasDefaultState(dir string) (bool, error) {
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
