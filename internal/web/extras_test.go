package web_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/runs"
	"github.com/akyrey/projector/internal/state"
	"github.com/akyrey/projector/internal/web"
)

func oneCommand() *config.Config {
	return &config.Config{Commands: map[string]config.Command{"hi": cmd("echo hi")}}
}

func TestFavourites(t *testing.T) {
	e := newEnv(t, nil)
	e.addProject("my api", oneCommand())
	path := "/api/favourites/my%20api/hi"
	list := func() []state.Favourite {
		return decode[[]state.Favourite](t, e.do(http.MethodGet, "/api/favourites", ""), http.StatusOK)
	}

	if resp := e.do(http.MethodPut, path, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("add: status %d", resp.StatusCode)
	}
	if got := list(); !slices.Equal(got, []state.Favourite{{Project: "my api", Command: "hi"}}) {
		t.Errorf("after adding: %v", got)
	}
	if resp := e.do(http.MethodPut, "/api/favourites/my%20api/nope", ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown command: status %d, want 404", resp.StatusCode)
	}
	if resp := e.do(http.MethodDelete, path, ""); resp.StatusCode != http.StatusNoContent {
		t.Errorf("remove: status %d", resp.StatusCode)
	}
	if got := list(); got == nil || len(got) != 0 {
		t.Errorf("after removing: %#v, want []", got)
	}
}

func TestListCommands(t *testing.T) {
	e := newEnv(t, nil)
	e.addProject("api", oneCommand())
	got := decode[[]map[string]any](t, e.do(http.MethodGet, "/api/commands", ""), http.StatusOK)
	if len(got) != 1 || got[0]["project"] != "api" || got[0]["name"] != "hi" {
		t.Errorf("got %v", got)
	}
}

func TestOpenTerminal(t *testing.T) {
	var gotDir string
	var gotArgs []string
	var fail error
	e := newEnvWith(t, nil, web.WithTerminal(func(dir string, args []string) error {
		gotDir, gotArgs = dir, args
		return fail
	}))
	dir := e.addProject("api", oneCommand())

	if resp := e.do(http.MethodPost, "/api/terminal", `{"project":"api","command":"hi","args":["a b"]}`); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if want := []string{"run", "hi", "api", "--", "'a b'"}; gotDir != dir || !slices.Equal(gotArgs, want) {
		t.Errorf("opened %q in %q, want %q in %q", gotArgs, gotDir, want, dir)
	}
	if resp := e.do(http.MethodPost, "/api/terminal", `{"project":"api","command":"nope"}`); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown command: status %d, want 404", resp.StatusCode)
	}
	fail = errors.New("boom")
	if resp := e.do(http.MethodPost, "/api/terminal", `{"project":"api","command":"hi"}`); resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("failing terminal: status %d, want 500", resp.StatusCode)
	}
}

func TestOnRunFinished(t *testing.T) {
	finished := make(chan runs.Info, 1)
	e := newEnvWith(t, nil, web.WithOnRunFinished(func(i runs.Info) { finished <- i }))
	e.addProject("api", oneCommand())
	e.do(http.MethodPost, "/api/runs", `{"project":"api","command":"hi"}`)
	select {
	case i := <-finished:
		if i.Command != "hi" || i.Status != runs.Succeeded {
			t.Errorf("got %+v", i)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("not called")
	}
}
