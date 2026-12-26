// Package shellenv reads the environment a user's terminal would have. Apps
// started from Finder or a desktop launcher get a minimal one, without the PATH
// entries and variables set in shell startup files, so tools such as docker or
// pnpm are not found.
package shellenv

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	// loadTimeout bounds slow (or prompting) shell startup files.
	loadTimeout = 10 * time.Second

	// waitDelay bounds the wait for output pipes held by processes that the
	// startup files leave in the background.
	waitDelay = time.Second

	// marker separates the environment from what startup files print.
	marker = "__PROJECTOR_ENV__"

	// printEnv works in POSIX shells and fish. NUL separators keep values
	// with newlines whole.
	printEnv = "printf %s " + marker + "; /usr/bin/env -0; printf %s " + marker
)

// shellOnly are variables that describe the shell process itself.
var shellOnly = map[string]bool{"_": true, "PWD": true, "OLDPWD": true, "SHLVL": true, "TERM": true}

// Load runs the user's shell as an interactive login shell in dir and returns
// its environment as "KEY=value" entries. Starting it in dir lets version
// managers that hook into the shell (mise, asdf...) pick the tools of that
// project. base is the environment the shell starts from.
func Load(ctx context.Context, dir string, base []string) ([]string, error) {
	if runtime.GOOS == "windows" {
		return base, nil // apps inherit the user's environment there
	}

	ctx, cancel := context.WithTimeout(ctx, loadTimeout)
	defer cancel()

	shell := userShell(base)
	cmd := exec.CommandContext(ctx, shell, "-ilc", printEnv)
	cmd.Dir = dir
	cmd.Env = base
	cmd.WaitDelay = waitDelay
	detach(cmd)

	out, err := cmd.Output()
	env, ok := parse(out)
	if ok {
		return env, nil // whatever the startup files returned
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil {
		err = errors.New("no environment in its output")
	}
	return nil, fmt.Errorf("read environment from %s: %w", shell, err)
}

// parse extracts the entries printed by printEnv.
func parse(out []byte) ([]string, bool) {
	_, rest, ok := bytes.Cut(out, []byte(marker))
	if !ok {
		return nil, false
	}
	end := bytes.LastIndex(rest, []byte(marker))
	if end < 0 {
		return nil, false
	}
	var env []string
	for _, entry := range strings.Split(string(rest[:end]), "\x00") {
		key, _, ok := strings.Cut(entry, "=")
		if ok && !shellOnly[key] {
			env = append(env, entry)
		}
	}
	return env, len(env) > 0
}

// userShell returns $SHELL from env, or the platform's default shell.
func userShell(env []string) string {
	for _, entry := range env {
		if shell, ok := strings.CutPrefix(entry, "SHELL="); ok && shell != "" {
			return shell
		}
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	if _, err := os.Stat("/bin/bash"); err == nil {
		return "/bin/bash"
	}
	return "/bin/sh"
}
