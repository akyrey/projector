//go:build !windows

package terminal_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/terminal"
)

func TestScript(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's here")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, argv ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "run.command")
		if err := os.WriteFile(path, []byte(terminal.Script("/bin/sh", dir, argv)), 0o700); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(path)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}
		cmd.Stdin = strings.NewReader("\n")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("script: %v", err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the script is still there: %v", err)
		}
		return string(out)
	}

	t.Run("passes arguments literally, in the folder", func(t *testing.T) {
		out := run(t, "/bin/sh", "-c", `printf '[%s]' "$@"; pwd`, "sh", "a  b", "$HOME", "it's; exit")
		if !strings.Contains(out, "[a  b][$HOME][it's; exit]") || !strings.Contains(out, "it's here\n") {
			t.Errorf("output = %q", out)
		}
		if !strings.Contains(out, "Done. Press Enter") {
			t.Errorf("output does not say it is done: %q", out)
		}
	})
	t.Run("reports a failure", func(t *testing.T) {
		if out := run(t, "/bin/sh", "-c", "exit 3"); !strings.Contains(out, "Failed (code 3).") {
			t.Errorf("output = %q", out)
		}
	})
}

func TestLauncher(t *testing.T) {
	with := func(installed ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			if slices.Contains(installed, name) {
				return "/usr/bin/" + name, nil
			}
			return "", exec.ErrNotFound
		}
	}
	for _, tt := range []struct {
		name, goos string
		lookPath   func(string) (string, error)
		want       []string
		wantErr    error
	}{
		{"macOS", "darwin", with(), []string{"open"}, nil},
		{"Ubuntu", "linux", with("gnome-terminal", "x-terminal-emulator"), []string{"x-terminal-emulator", "-e"}, nil},
		{"no terminal", "linux", with(), nil, terminal.ErrUnavailable},
		{"Windows", "windows", with(), nil, terminal.ErrUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := terminal.Launcher(tt.goos, tt.lookPath)
			if !errors.Is(err, tt.wantErr) || !slices.Equal(got, tt.want) {
				t.Errorf("got %v, %v; want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
