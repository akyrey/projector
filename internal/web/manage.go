package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/project"
)

// FolderPicker asks the user for a folder with a native dialog. It returns ""
// when they cancel.
type FolderPicker func(ctx context.Context) (string, error)

// AppInfo tells the page what it runs in.
type AppInfo struct {
	Version string `json:"version"`
	// Desktop is true in the desktop app, false in `projector serve`.
	Desktop bool `json:"desktop"`
	// Warning, if set, is a problem at startup the user should know about.
	Warning string `json:"warning,omitempty"`
}

// WithAppInfo sets what GET /api/app reports.
func WithAppInfo(info AppInfo) Option { return func(s *Server) { s.info = info } }

// WithFolderPicker lets the page open a native folder dialog.
func WithFolderPicker(pick FolderPicker) Option { return func(s *Server) { s.pickFolder = pick } }

type appInfoJSON struct {
	AppInfo
	OS            string `json:"os"`
	CanPickFolder bool   `json:"canPickFolder"`
	// CanOpenTerminal is true when POST /api/terminal works.
	CanOpenTerminal bool `json:"canOpenTerminal"`
}

func (s *Server) appInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, appInfoJSON{
		AppInfo: s.info, OS: runtime.GOOS,
		CanPickFolder: s.pickFolder != nil, CanOpenTerminal: s.runInTerminal != nil,
	})
}

type addProjectRequest struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func (s *Server) addProject(w http.ResponseWriter, r *http.Request) {
	var req addProjectRequest
	if !decodeBody(w, r, &req) {
		return
	}
	err := s.app.AddProject(req.Name, req.Path)
	switch {
	case errors.Is(err, app.ErrInvalidProject):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, project.ErrAlreadyExists):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// removeProject forgets a project. Its files are left alone.
func (s *Server) removeProject(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if _, ok := s.lookupProject(w, name); !ok {
		return
	}
	if err := s.app.Registry().Remove(name); err != nil && !errors.Is(err, project.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) pickProjectFolder(w http.ResponseWriter, r *http.Request) {
	if s.pickFolder == nil {
		writeError(w, http.StatusNotFound, "folder dialogs need the desktop app")
		return
	}
	path, err := s.pickFolder(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("choose folder: %v", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": path})
}

// decodeBody strictly decodes a JSON request into v, writing a 400 when it
// cannot.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid request: %v", err))
		return false
	}
	return true
}
