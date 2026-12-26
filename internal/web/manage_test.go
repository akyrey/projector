package web_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/web"
)

func TestAddAndRemoveProject(t *testing.T) {
	e := newEnv(t, nil)
	dir := t.TempDir()
	body := `{"name":"api","path":` + strconv.Quote(dir) + `}`

	if resp := e.do(http.MethodPost, "/api/projects", body); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("add: status %d", resp.StatusCode)
	}
	got := decode[map[string]any](t, e.do(http.MethodGet, "/api/projects/api", ""), http.StatusOK)
	if got["dir"] != dir {
		t.Errorf("dir = %v, want %s", got["dir"], dir)
	}
	if resp := e.do(http.MethodPost, "/api/projects", body); resp.StatusCode != http.StatusConflict {
		t.Errorf("add twice: status %d, want 409", resp.StatusCode)
	}
	if resp := e.do(http.MethodDelete, "/api/projects/api", ""); resp.StatusCode != http.StatusNoContent {
		t.Errorf("remove: status %d", resp.StatusCode)
	}
	if resp := e.do(http.MethodDelete, "/api/projects/api", ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("remove twice: status %d, want 404", resp.StatusCode)
	}
}

func TestAddProject_Invalid(t *testing.T) {
	e := newEnv(t, nil)
	missing := strconv.Quote(filepath.Join(t.TempDir(), "nope"))
	for name, body := range map[string]string{
		"missing folder": `{"name":"api","path":` + missing + `}`,
		"unknown field":  `{"name":"api","path":"/","cmd":"x"}`,
		"not json":       `nope`,
	} {
		if resp := e.do(http.MethodPost, "/api/projects", body); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, resp.StatusCode)
		}
	}
}

func TestPickFolder(t *testing.T) {
	picker := func(path string, err error) web.Option {
		return web.WithFolderPicker(func(context.Context) (string, error) { return path, err })
	}
	t.Run("chosen", func(t *testing.T) {
		e := newEnvWith(t, nil, picker("/code/api", nil))
		if got := decode[map[string]string](t, e.do(http.MethodPost, "/api/pick-folder", ""), http.StatusOK); got["path"] != "/code/api" {
			t.Errorf("got %v", got)
		}
	})
	t.Run("fails", func(t *testing.T) {
		e := newEnvWith(t, nil, picker("", errors.New("boom")))
		if resp := e.do(http.MethodPost, "/api/pick-folder", ""); resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("status %d, want 500", resp.StatusCode)
		}
	})
	t.Run("not in the browser", func(t *testing.T) {
		if resp := newEnv(t, nil).do(http.MethodPost, "/api/pick-folder", ""); resp.StatusCode != http.StatusNotFound {
			t.Errorf("status %d, want 404", resp.StatusCode)
		}
	})
}

func TestAppInfo(t *testing.T) {
	e := newEnvWith(t, nil, web.WithAppInfo(web.AppInfo{Version: "v1", Desktop: true, Warning: "careful"}))
	got := decode[map[string]any](t, e.do(http.MethodGet, "/api/app", ""), http.StatusOK)
	if got["version"] != "v1" || got["desktop"] != true || got["warning"] != "careful" || got["canPickFolder"] != false {
		t.Errorf("got %v", got)
	}
}

func TestPageWithoutFrontend(t *testing.T) {
	e := newEnvWith(t, nil, web.WithUI(nil))
	resp := e.do(http.MethodGet, "/", "")
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "not included in this build") {
		t.Errorf("page = %s", body)
	}
}

func TestProjectDetail_HasCommandsAfterAdding(t *testing.T) {
	e := newEnv(t, nil)
	e.addProject("api", &config.Config{Commands: map[string]config.Command{"hi": cmd("echo hi")}})
	got := decode[struct{ Commands []struct{ Name string } }](t, e.do(http.MethodGet, "/api/projects/api", ""), http.StatusOK)
	if len(got.Commands) != 1 || got.Commands[0].Name != "hi" {
		t.Errorf("commands = %+v", got.Commands)
	}
}
