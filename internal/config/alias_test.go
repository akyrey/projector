package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akyrey/projector/internal/config"
)

// loadLayers merges parent (a folder's config) and child (a project in it) and
// returns the commands resolved for the child.
func loadLayers(t *testing.T, parent, child string) map[string]config.Command {
	t.Helper()
	parentDir := t.TempDir()
	childDir := filepath.Join(parentDir, "child")
	if err := os.Mkdir(childDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for dir, content := range map[string]string{parentDir: parent, childDir: child} {
		if err := os.WriteFile(filepath.Join(dir, config.LocalConfigName), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	merged, err := config.NewLoaderWithGlobal(filepath.Join(t.TempDir(), "none.yaml")).Load(childDir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return merged.Commands
}

func TestLoad_AliasResolution(t *testing.T) {
	tests := map[string]struct {
		parent, child string
		want          map[string]string // command or alias -> cmd it runs
	}{
		"alias of a service command runs the generated cmd": {
			child: `
services: {sail: {exec: sail, commands: {artisan: php artisan}}}
commands: {artisan: {description: Run artisan, aliases: [art]}}`,
			want: map[string]string{"artisan": "sail php artisan", "art": "sail php artisan"},
		},
		"inherited alias follows a closer redefinition": {
			parent: `commands: {down: {cmd: parent, aliases: [stop]}}`,
			child:  `commands: {down: {cmd: child}}`,
			want:   map[string]string{"down": "child", "stop": "child"},
		},
		"command beats an alias of the same name in one file": {
			child: `commands: {foo: {cmd: foo, aliases: [bar]}, bar: {cmd: bar}}`,
			want:  map[string]string{"foo": "foo", "bar": "bar"},
		},
		"first command by name keeps an alias declared twice": {
			child: `commands: {b: {cmd: b, aliases: [x]}, a: {cmd: a, aliases: [x]}}`,
			want:  map[string]string{"x": "a"},
		},
		"closer command beats a farther alias": {
			parent: `commands: {down: {cmd: down, aliases: [stop]}}`,
			child:  `commands: {stop: {cmd: stop}}`,
			want:   map[string]string{"down": "down", "stop": "stop"},
		},
		"closer alias beats a farther command and takes over its aliases": {
			parent: `commands: {stop: {cmd: old, aliases: [halt]}}`,
			child:  `commands: {down: {cmd: down, aliases: [stop]}}`,
			want:   map[string]string{"down": "down", "stop": "down", "halt": "down"},
		},
		"services of one file sharing a command: first by name wins": {
			child: `services: {b: {exec: b, commands: {x: x}}, a: {exec: a, commands: {x: x}}}`,
			want:  map[string]string{"x": "a x"},
		},
		"closer service wins a shared command": {
			parent: `services: {a: {exec: a, commands: {x: x}}}`,
			child:  `services: {b: {exec: b, commands: {x: x}}}`,
			want:   map[string]string{"x": "b x"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for range 20 { // map iteration order must not matter
				commands := loadLayers(t, tt.parent, tt.child)
				for cmd, want := range tt.want {
					if got := commands[cmd].Cmd.String(); got != want {
						t.Fatalf("%s runs %q, want %q", cmd, got, want)
					}
				}
			}
		})
	}
}

func TestLoad_AliasesListWhatResolvesToTheCommand(t *testing.T) {
	commands := loadLayers(t,
		`commands: {down: {cmd: parent, aliases: [stop, halt]}}`,
		`commands: {down: {cmd: child, aliases: [d]}, halt: {cmd: halt}}`)

	got := commands["down"].Aliases
	if len(got) != 2 || got[0] != "d" || got[1] != "stop" {
		t.Errorf("aliases = %v, want [d stop]", got)
	}
}
