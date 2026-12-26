//go:build windows

package shellenv

import "os/exec"

func detach(*exec.Cmd) {}
