package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/project"
)

func echo(text string, deps ...string) config.Command {
	return config.Command{Cmd: config.NewStringOrList("echo " + text), DependsOn: deps}
}

func commandsOf(m map[string]config.Command) *config.Config { return &config.Config{Commands: m} }

func TestRun_LocalDepsMayHaveCrossProjectDeps(t *testing.T) {
	f := newFixture(t)
	f.addProject(t, "lib", commandsOf(map[string]config.Command{"build": echo("lib-build")}))
	dir := f.addProject(t, "web", commandsOf(map[string]config.Command{
		"build":  echo("web-build", "^lib:build"),
		"deploy": echo("web-deploy", "build"),
	}))
	f.addProject(t, "app", commandsOf(map[string]config.Command{"up": echo("app-up", "^web:deploy")}))

	const chain = "lib-build web-build web-deploy"
	for name, tt := range map[string]struct {
		req  app.RunRequest
		want string
	}{
		"in dir":                      {app.RunRequest{Command: "deploy", Dir: dir}, chain},
		"named project":               {app.RunRequest{Command: "deploy", Projects: []string{"web"}}, chain},
		"through a cross-project dep": {app.RunRequest{Command: "up", Projects: []string{"app"}}, chain + " app-up"},
	} {
		t.Run(name, func(t *testing.T) {
			r, out := bufRunner()
			if err := f.app.Run(context.Background(), r, tt.req); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := strings.Join(strings.Fields(out.String()), " "); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRun_NamedProjectThatIsAlsoADependencyRunsOnce(t *testing.T) {
	f := newFixture(t)
	api := echo("api-start")
	api.Aliases = []string{"up"}
	api.Once = []config.OnceStep{{ID: "seed", Cmd: config.NewStringOrList("echo seeded")}}
	f.addProject(t, "api", commandsOf(map[string]config.Command{"start": api}))
	// The dependency names the alias: it is still the same command.
	f.addProject(t, "web", commandsOf(map[string]config.Command{"start": echo("web-start", "^api:up")}))
	r, out := bufRunner()

	err := f.app.Run(context.Background(), r, app.RunRequest{
		Command: "start", Projects: []string{"web", "api", "web"}, ExtraArgs: []string{"--flag"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Extra args reach every named project, also one that ran as a dependency.
	for _, want := range []string{"api-start --flag", "web-start --flag", "echo seeded"} {
		want = strings.TrimPrefix(want, "echo ")
		if n := strings.Count(out.String(), want); n != 1 {
			t.Errorf("%q printed %d times, want once:\n%s", want, n, out)
		}
	}
}

// Local deps are looked up by command name: a project's name, which may equal
// that of another command, must not matter.
func TestRun_LocalDepsInSeveralProjects(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"api", "web"} {
		f.addProject(t, name, commandsOf(map[string]config.Command{
			"install": echo("install"),
			"build":   echo("build", "install"),
			"api":     echo("wrong"),
		}))
	}
	r, out := bufRunner()

	if err := f.app.Run(context.Background(), r, app.RunRequest{Command: "build", Projects: []string{"api", "web"}}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, want := range []string{"[api] install\n", "[api] build\n", "[web] install\n", "[web] build\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out.String(), "wrong") {
		t.Errorf("ran the command named like the project:\n%s", out)
	}
}

func TestRun_ReportsEveryFailingProject(t *testing.T) {
	f := newFixture(t)
	marker := filepath.Join(t.TempDir(), "done")
	f.addProject(t, "a", cmds(map[string]string{"go": "exit 3"}))
	f.addProject(t, "b", cmds(map[string]string{"go": "sleep 0.3; touch " + marker}))
	f.addProject(t, "c", cmds(map[string]string{"go": "sleep 0.1; exit 4"}))
	r, _ := bufRunner()

	err := f.app.Run(context.Background(), r, app.RunRequest{Command: "go", Projects: []string{"a", "b", "c"}})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"2 of 3 projects failed", "[a]", "exit status 3", "[c]", "exit status 4"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error misses %q: %v", want, err)
		}
	}
	if _, statErr := os.Stat(marker); statErr != nil {
		t.Error("b did not finish after a failed")
	}
}

func TestRun_InDirUsesTheProjectRoot(t *testing.T) {
	const pwd = `commands: {where: {cmd: "pwd -P"}}`
	home := t.TempDir()
	t.Setenv("HOME", home)
	mk := func(parts ...string) string {
		t.Helper()
		dir := filepath.Join(append([]string{home}, parts...)...)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	write := func(dir string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, config.LocalConfigName), []byte(pwd), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(home) // defaults for everything below; home itself is never a root
	write(mk("work"))
	write(mk("work", "own"))
	mk("work", "own", "src")
	mk("work", "repo", ".git")
	mk("work", "repo", "src")
	registered := mk("work", "registered")
	mk("work", "registered", "src")
	mk("loose", "src")

	f := newFixture(t)
	if err := project.NewRegistry(f.loader).Add("registered", registered); err != nil {
		t.Fatal(err)
	}

	for name, tt := range map[string]struct{ dir, want string }{
		"nearest config":                    {"work/own/src", "work/own"},
		"the root itself":                   {"work/own", "work/own"},
		"git repo using a shared config":    {"work/repo/src", "work/repo"},
		"registered project, shared config": {"work/registered/src", "work/registered"},
		"nothing below home marks a root":   {"loose/src", "loose/src"},
	} {
		t.Run(name, func(t *testing.T) {
			r, out := bufRunner()
			if err := f.app.Run(context.Background(), r, app.RunRequest{Command: "where", Dir: filepath.Join(home, tt.dir)}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			want, err := filepath.EvalSymlinks(filepath.Join(home, tt.want))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(out.String()); got != want {
				t.Errorf("ran in %s, want %s", got, want)
			}
		})
	}

	t.Run("missing dir", func(t *testing.T) {
		r, out := bufRunner()
		if err := f.app.Run(context.Background(), r, app.RunRequest{Command: "where", Dir: filepath.Join(home, "work", "own", "nope")}); err == nil {
			t.Errorf("want an error, ran: %s", out)
		}
	})
}
