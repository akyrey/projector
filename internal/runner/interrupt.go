package runner

import "errors"

// ErrInterrupted is returned when the user interrupted a run before all of its
// steps started.
var ErrInterrupted = errors.New("interrupted")

// WithInterrupt makes the runner stop starting new steps once ch is closed,
// while leaving a running command alone. It is meant for Ctrl+C: the terminal
// already sends SIGINT to the command itself, which may need time to clean up
// (docker compose up) or use it for something else (a REPL). To stop a running
// command, cancel the context instead.
func WithInterrupt(ch <-chan struct{}) Option {
	return func(r *Runner) { r.interrupt = ch }
}

func (r *Runner) interrupted() bool {
	select {
	case <-r.interrupt: // never ready when nil
		return true
	default:
		return false
	}
}
