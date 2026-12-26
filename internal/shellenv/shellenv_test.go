//go:build !windows

package shellenv_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/shellenv"
)

// fakeShell writes a script that acts as $SHELL: it runs startup (its "startup
// files") and then the command it is given.
func fakeShell(t *testing.T, startup string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shell")
	script := "#!/bin/sh\n[ \"$1\" = -ilc ] || exit 9\n" + startup + "\neval \"$2\"\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	shell := fakeShell(t, `echo "Welcome!"
export PATH="/custom/bin:$PATH" MULTI="a
b=c" WHERE="$(pwd -P)"`)

	env, err := shellenv.Load(context.Background(), dir, []string{"SHELL=" + shell, "PATH=/usr/bin:/bin", "KEEP=1"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PATH=/custom/bin:/usr/bin:/bin", "MULTI=a\nb=c", "WHERE=" + realDir, "KEEP=1"} {
		if !slices.Contains(env, want) {
			t.Errorf("missing %q in %q", want, env)
		}
	}
	for _, entry := range env {
		if strings.HasPrefix(entry, "PWD=") || strings.HasPrefix(entry, "SHLVL=") || strings.Contains(entry, "Welcome") {
			t.Errorf("unexpected entry %q", entry)
		}
	}
}

func TestLoad_FailingShell(t *testing.T) {
	for name, shell := range map[string]string{
		"exits before running the command": fakeShell(t, "exit 1"),
		"does not exist":                   "/nonexistent/shell",
	} {
		t.Run(name, func(t *testing.T) {
			if env, err := shellenv.Load(context.Background(), t.TempDir(), []string{"SHELL=" + shell}); err == nil {
				t.Errorf("want an error, got %q", env)
			}
		})
	}
}
