package web

import (
	"fmt"
	"net/http"
)

// TerminalRunner opens a terminal in dir that runs projector with args.
type TerminalRunner func(dir string, args []string) error

// WithTerminal lets the page run commands in the user's terminal.
func WithTerminal(run TerminalRunner) Option { return func(s *Server) { s.runInTerminal = run } }

// openTerminal runs a command in a terminal instead of as a background run:
// it can then ask the user for input.
func (s *Server) openTerminal(w http.ResponseWriter, r *http.Request) {
	if s.runInTerminal == nil {
		writeError(w, http.StatusNotFound, "no terminal application found")
		return
	}
	var req startRunRequest
	if !decodeBody(w, r, &req) {
		return
	}
	proj, ok := s.lookupCommand(w, req.Project, req.Command)
	if !ok {
		return
	}
	args := []string{"run", req.Command, req.Project}
	if len(req.Args) > 0 {
		// `run` appends what follows -- to a shell command, so quote it.
		args = append(append(args, "--"), shellQuoteAll(req.Args)...)
	}
	if err := s.runInTerminal(proj.Path, args); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("open terminal: %v", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
