package app_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/config"
)

func TestCommands(t *testing.T) {
	f := newFixture(t)
	f.addProject(t, "web", commandsOf(map[string]config.Command{"start": echo("x"), "build": echo("x")}))
	start := echo("x")
	start.Aliases = []string{"up"}
	start.Description = "Start it"
	f.addProject(t, "api", commandsOf(map[string]config.Command{"start": start}))
	broken := f.addProject(t, "broken", commandsOf(nil))
	if err := os.WriteFile(filepath.Join(broken, config.LocalConfigName), []byte("commands: [nope"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := f.app.Commands()
	if err != nil {
		t.Fatal(err)
	}
	want := []app.ProjectCommand{
		{Project: "api", Name: "start", Description: "Start it", Aliases: []string{"up"}},
		{Project: "web", Name: "build", Aliases: []string{}},
		{Project: "web", Name: "start", Aliases: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
