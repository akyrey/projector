package app

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/akyrey/projector/internal/config"
)

// gitDirName marks the top of a git working tree (a file in worktrees and
// submodules).
const gitDirName = ".git"

// runDir returns the directory a command invoked from dir runs in: the nearest
// directory at or above dir that is a registered project, a git working tree,
// or holds a .projector.yaml. The first two keep a repository that only uses a
// config shared by its parent folder from running in that folder.
//
// The search stops below the home directory: defaults or dotfiles kept there
// do not make it a project. Without a match it returns dir. Symlinks are not
// resolved, so the command sees the path the user is in.
func (a *App) runDir(dir string) (string, error) {
	start, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	if info, err := os.Stat(start); err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	} else if !info.IsDir() {
		return "", fmt.Errorf("working directory %s is not a directory", start)
	}

	registered, err := a.registry.List()
	if err != nil {
		return "", fmt.Errorf("list projects: %w", err)
	}
	roots := make([]os.FileInfo, 0, len(registered))
	for _, p := range registered {
		if info, err := os.Stat(p.Path); err == nil {
			roots = append(roots, info)
		}
	}
	var home os.FileInfo
	if path, err := os.UserHomeDir(); err == nil {
		home, _ = os.Stat(path) // no home just means no upper bound
	}

	for curr := start; ; {
		info, err := os.Stat(curr)
		if err != nil {
			return "", fmt.Errorf("find project root: %w", err)
		}
		if home != nil && os.SameFile(info, home) {
			return start, nil
		}
		for _, root := range roots {
			if os.SameFile(info, root) {
				return curr, nil
			}
		}
		if exists(filepath.Join(curr, config.LocalConfigName)) || exists(filepath.Join(curr, gitDirName)) {
			return curr, nil
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			return start, nil
		}
		curr = parent
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
