package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/project"
)

func TestAddProject(t *testing.T) {
	f := newFixture(t)
	dir := t.TempDir()
	if err := f.app.AddProject(" my api ", dir); err != nil {
		t.Fatal(err)
	}
	got, err := f.app.Registry().Get("my api")
	if err != nil || got.Path != dir {
		t.Errorf("registered %+v, %v; want path %s", got, err, dir)
	}
	if err := f.app.AddProject("my api", dir); !errors.Is(err, project.ErrAlreadyExists) {
		t.Errorf("adding it twice: %v, want ErrAlreadyExists", err)
	}
}

func TestAddProject_Invalid(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, project, path string }{
		{"no name", "  ", dir},
		{"colon breaks ^project:command", "a:b", dir},
		{"slash", "a/b", dir},
		{"looks like a flag", "-a", dir},
		{"relative path", "api", "code/api"},
		{"missing folder", "api", filepath.Join(dir, "nope")},
		{"not a folder", "api", file},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := newFixture(t).app.AddProject(tt.project, tt.path); !errors.Is(err, app.ErrInvalidProject) {
				t.Errorf("err = %v, want ErrInvalidProject", err)
			}
		})
	}
}
