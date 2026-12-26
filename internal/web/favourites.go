package web

import (
	"net/http"

	"github.com/akyrey/projector/internal/state"
)

func (s *Server) listCommands(w http.ResponseWriter, _ *http.Request) {
	commands, err := s.app.Commands()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, commands)
}

func (s *Server) listFavourites(w http.ResponseWriter, _ *http.Request) {
	favourites, err := s.app.Favourites()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, favourites)
}

// setFavourite handles PUT (add) and DELETE (remove).
func (s *Server) setFavourite(w http.ResponseWriter, r *http.Request) {
	fav := state.Favourite{Project: r.PathValue("project"), Command: r.PathValue("command")}
	on := r.Method == http.MethodPut
	if on {
		if _, ok := s.lookupCommand(w, fav.Project, fav.Command); !ok {
			return
		}
	}
	if err := s.app.SetFavourite(fav, on); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
