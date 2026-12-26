package desktop_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akyrey/projector/internal/desktop"
)

func TestPrefs_RoundTrip(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	path, err := desktop.PrefsPath()
	if err != nil {
		t.Fatal(err)
	}

	empty, err := desktop.LoadPrefs(path)
	if err != nil || empty.Window != nil {
		t.Fatalf("missing file: %+v, %v", empty, err)
	}

	want := desktop.Bounds{X: 1, Y: 2, Width: 1300, Height: 700, Maximised: true}
	if err := desktop.SavePrefs(path, desktop.Prefs{Window: &want}); err != nil {
		t.Fatal(err)
	}
	got, err := desktop.LoadPrefs(path)
	if err != nil || got.Window == nil || *got.Window != want {
		t.Errorf("loaded %+v, %v; want %+v", got.Window, err, want)
	}
}

func TestLoadPrefs_CorruptFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "desktop.json")
	if err := os.WriteFile(path, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := desktop.LoadPrefs(path); err == nil {
		t.Error("want an error for a corrupt file")
	}
}

func TestLaunchedFromBundle(t *testing.T) {
	for path, want := range map[string]bool{
		"/Applications/Projector.app/Contents/MacOS/projector": true,
		"projector":                     false,
		"/opt/homebrew/bin/projector":   false,
		"/Users/me/projector.app-notes": false,
	} {
		if got := desktop.LaunchedFromBundle(path); got != want {
			t.Errorf("LaunchedFromBundle(%q) = %v, want %v", path, got, want)
		}
	}
}
