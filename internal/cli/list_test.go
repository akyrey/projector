package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/cli"
	"github.com/akyrey/projector/internal/config"
)

const listConfig = `
services:
  sail:
    exec: docker compose exec app
    commands:
      composer: composer
commands:
  start:
    cmd: [sail up -d, sail artisan queue:restart]
    description: Start Laravel
    aliases: [up, s]
    env: {XDEBUG: "1"}
    preconditions: [docker info]
    depends_on: [install]
  install:
    cmd: npm ci
  check:
    depends_on: [install, composer]
  update:
    cmd: "true"
    description: Update deps
    once:
      - {id: backfill, description: Backfill wallets, cmd: echo fill}
  long:
    cmd: "echo LONG-START xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx LONG-END"
  script:
    cmd: |
      echo first
      echo second
  broken: {}
`

// runList runs `projector list args...` in dir and returns its output.
func runList(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := cli.NewRootCmdWithGlobal("test", filepath.Join(t.TempDir(), "global.yaml"))
	root.SetOut(&out)
	root.SetArgs(append([]string{"list", "--pwd", dir}, args...))
	err := root.Execute()
	return out.String(), err
}

// listDir returns a directory holding a .projector.yaml with content.
func listDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.LocalConfigName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestList_PrintsOneLinePerCommand(t *testing.T) {
	out, err := runList(t, listDir(t, listConfig))
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	want := `Available commands (8):

  broken         (no command)
  check          runs install, composer
  composer       $ docker compose exec app composer
  install        $ npm ci
  long           $ echo LONG-START ` + strings.Repeat("x", 53) + `…
  script         $ echo first …
  start (s, up)  Start Laravel
  update         Update deps

Run 'projector list <command>' for details, or 'projector list -v' for all of them.
`
	if out != want {
		t.Errorf("output:\n%s\nwant:\n%s", out, want)
	}
}

func TestList_CommandDetails(t *testing.T) {
	dir := listDir(t, listConfig)
	want := `start (s, up)
  Start Laravel

  cmd            sail up -d
                 sail artisan queue:restart
  env            XDEBUG=1
  preconditions  docker info
  depends_on     install
`
	for _, name := range []string{"start", "up"} {
		out, err := runList(t, dir, name)
		if err != nil {
			t.Fatalf("list %s: %v", name, err)
		}
		if out != want {
			t.Errorf("list %s:\n%s\nwant:\n%s", name, out, want)
		}
	}

	out, err := runList(t, dir, "update")
	if err != nil {
		t.Fatalf("list update: %v", err)
	}
	if !strings.Contains(out, "once           backfill: echo fill (Backfill wallets)") {
		t.Errorf("once step missing:\n%s", out)
	}
}

func TestList_VerboseShowsEveryCommandOnceInFull(t *testing.T) {
	out, err := runList(t, listDir(t, listConfig), "-v")
	if err != nil {
		t.Fatalf("list -v: %v", err)
	}
	for _, want := range []string{"LONG-END", "echo second", "XDEBUG=1", "backfill: echo fill"} {
		if n := strings.Count(out, want); n != 1 {
			t.Errorf("%q appears %d times, want 1:\n%s", want, n, out)
		}
	}
}

func TestList_UnknownCommand(t *testing.T) {
	_, err := runList(t, listDir(t, listConfig), "nope")
	if err == nil || !strings.Contains(err.Error(), `"nope" not found`) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestList_NoCommands(t *testing.T) {
	out, err := runList(t, t.TempDir())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(out, "No commands defined") {
		t.Errorf("output = %q", out)
	}
}

// An alias whose canonical command no longer declares it (a closer file
// redefined the command) runs something else, so it must not be folded.
func TestList_KeepsAliasThatResolvesToAnotherDefinition(t *testing.T) {
	parent := listDir(t, "commands: {down: {cmd: echo parent, aliases: [stop]}}")
	child := filepath.Join(parent, "child")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	local := "commands: {down: {cmd: echo child}}"
	if err := os.WriteFile(filepath.Join(child, config.LocalConfigName), []byte(local), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runList(t, child)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, want := range []string{"  down  $ echo child\n", "  stop  $ echo parent\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}
