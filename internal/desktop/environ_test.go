//go:build !windows

package desktop_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akyrey/projector/internal/desktop"
)

func TestUseShellEnvironment(t *testing.T) {
	shell := filepath.Join(t.TempDir(), "shell")
	script := "#!/bin/sh\nexport FROM_RC=\"rc$FROM_RC\" WHERE=\"${PWD##*/}\"\neval \"$2\"\n"
	if err := os.WriteFile(shell, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", shell)
	t.Setenv("FROM_RC", "") // restored after the test
	t.Setenv("WHERE", "")
	project := filepath.Join(t.TempDir(), "api")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}

	environ, err := desktop.UseShellEnvironment(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("FROM_RC"); got != "rc" {
		t.Errorf("process FROM_RC = %q, want rc", got)
	}
	env := environ(context.Background(), project)
	for _, want := range []string{"WHERE=api", "FROM_RC=rc"} { // rc files run once, not twice
		if !slices.Contains(env, want) {
			t.Errorf("missing %q in the project's environment", want)
		}
	}
}

func TestUseShellEnvironment_BrokenShell(t *testing.T) {
	t.Setenv("SHELL", "/nonexistent/shell")
	environ, err := desktop.UseShellEnvironment(context.Background())
	if err == nil {
		t.Error("want an error to show the user")
	}
	if env := environ(context.Background(), t.TempDir()); len(env) == 0 {
		t.Error("commands must still get the app's own environment")
	}
}
