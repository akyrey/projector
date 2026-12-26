//go:build windows

package runner

import "os/exec"

// isolate bounds the wait for output pipes held open by child processes;
// Windows has no process groups to signal.
func isolate(cmd *exec.Cmd) {
	cmd.WaitDelay = killGrace
}

// terminate bounds the wait like isolate; Windows has no SIGTERM, so
// cancelling kills the command.
func terminate(cmd *exec.Cmd) {
	cmd.WaitDelay = killGrace
}
