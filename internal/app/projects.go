package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrInvalidProject is returned by AddProject for a name or folder that cannot
// be registered. Its message is meant for the user.
var ErrInvalidProject = errors.New("invalid project")

// reservedNameChars have a meaning in `^project:command` dependencies, URLs or
// command lines.
const reservedNameChars = `:/\^`

// AddProject registers the folder at path under name. Unlike the registry it
// checks both, for front ends where neither comes from a shell.
func (a *App) AddProject(name, path string) error {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return fmt.Errorf("%w: enter a name", ErrInvalidProject)
	case strings.HasPrefix(name, "-"):
		return fmt.Errorf("%w: the name cannot start with a dash", ErrInvalidProject)
	case strings.ContainsAny(name, reservedNameChars):
		return fmt.Errorf("%w: the name cannot contain any of : / \\ ^", ErrInvalidProject)
	case !filepath.IsAbs(path):
		return fmt.Errorf("%w: enter the full path of the folder", ErrInvalidProject)
	}
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: folder %s does not exist", ErrInvalidProject, path)
	case err != nil:
		return fmt.Errorf("open project folder: %w", err)
	case !info.IsDir():
		return fmt.Errorf("%w: %s is not a folder", ErrInvalidProject, path)
	}
	return a.registry.Add(name, filepath.Clean(path))
}
