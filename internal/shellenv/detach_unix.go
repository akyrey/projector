//go:build !windows

package shellenv

import (
	"os/exec"
	"syscall"
)

// detach runs cmd in its own session: an interactive shell would otherwise
// take over the terminal projector was started from, if any.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
