//go:build !windows

package terminal

import (
	"os/exec"
	"syscall"
)

// detach runs cmd in its own session, so the terminal outlives projector.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
