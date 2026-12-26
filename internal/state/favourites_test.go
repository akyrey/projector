package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akyrey/projector/internal/state"
)

func TestFavourites(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	f := state.NewFavourites(dir)
	start := state.Favourite{Project: "api", Command: "start"}
	test := state.Favourite{Project: "api", Command: "test"}

	for _, step := range []struct {
		fav  state.Favourite
		on   bool
		want []state.Favourite
	}{
		{start, false, []state.Favourite{}},
		{start, true, []state.Favourite{start}},
		{test, true, []state.Favourite{start, test}},
		{start, true, []state.Favourite{start, test}},
		{start, false, []state.Favourite{test}},
		{test, false, []state.Favourite{}},
	} {
		if err := f.Set(step.fav, step.on); err != nil {
			t.Fatal(err)
		}
		got, err := state.NewFavourites(dir).List()
		if err != nil || got == nil || !slices.Equal(got, step.want) {
			t.Errorf("after Set(%v, %v): %v, %v; want %v", step.fav, step.on, got, err, step.want)
		}
	}
}

func TestFavourites_CorruptFileIsNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "favourites.yaml")
	if err := os.WriteFile(path, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := state.NewFavourites(dir).Set(state.Favourite{Project: "a", Command: "b"}, true); err == nil {
		t.Error("want an error")
	}
	if data, _ := os.ReadFile(path); string(data) != "{nope" {
		t.Errorf("file changed to %q", data)
	}
}
