// Package terminal opens projector commands in the user's terminal, for those
// that need one: they ask questions, or are a shell themselves.
package terminal

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// ErrUnavailable is returned when no terminal is known on this system.
var ErrUnavailable = errors.New("no terminal application found")

// linuxTerminals are tried in order; the script's path is appended.
// x-terminal-emulator is the default terminal on Debian and Ubuntu.
var linuxTerminals = [][]string{
	{"xdg-terminal-exec"},
	{"x-terminal-emulator", "-e"},
	{"gnome-terminal", "--"},
	{"konsole", "-e"},
	{"xterm", "-e"},
}

// Available reports whether Run can open a terminal here.
func Available() bool {
	_, err := launcher(runtime.GOOS, exec.LookPath)
	return err == nil
}

// launcher returns the command that opens a script in a terminal.
func launcher(goos string, lookPath func(string) (string, error)) ([]string, error) {
	switch goos {
	case "darwin":
		return []string{"open"}, nil // .command files open in the terminal
	case "windows":
		return nil, ErrUnavailable
	}
	for _, candidate := range linuxTerminals {
		if _, err := lookPath(candidate[0]); err == nil {
			return candidate, nil
		}
	}
	return nil, ErrUnavailable
}

// Run opens a terminal in dir that runs this projector binary with args.
func Run(dir string, args []string) error {
	launch, err := launcher(runtime.GOOS, exec.LookPath)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find projector: %w", err)
	}
	path, err := writeScript(Script(os.Getenv("SHELL"), dir, append([]string{self}, args...)))
	if err != nil {
		return err
	}

	cmd := exec.Command(launch[0], append(launch[1:len(launch):len(launch)], path)...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("open terminal: %w", err)
	}
	go func() { _ = cmd.Wait() }() // reap the launcher
	return nil
}

// Script returns a shell script that runs argv in dir through the user's login
// shell, so that it gets the same tools as when typed there, and keeps the
// window open until the user has read the result. It deletes itself.
func Script(shell, dir string, argv []string) string {
	if shell == "" {
		shell = "/bin/sh"
	}
	words := make([]string, len(argv))
	for i, arg := range argv {
		words[i] = quote(arg)
	}
	return strings.Join([]string{
		"#!/bin/sh",
		`rm -f -- "$0"`,
		"trap : INT # Ctrl+C stops the command, not this script",
		"cd " + quote(dir) + " || exit 1",
		quote(shell) + " -ilc " + quote(strings.Join(words, " ")),
		"code=$?",
		`if [ "$code" -eq 0 ]; then printf '\nDone.'; else printf '\nFailed (code %s).' "$code"; fi`,
		`printf ' Press Enter to close. '`,
		"read -r _",
		"",
	}, "\n")
}

func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func writeScript(script string) (path string, err error) {
	f, err := os.CreateTemp("", "projector-*.command")
	if err != nil {
		return "", fmt.Errorf("create terminal script: %w", err)
	}
	_, err = f.WriteString(script)
	err = errors.Join(err, f.Chmod(0o700), f.Close())
	if err != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("write terminal script: %w", err)
	}
	return f.Name(), nil
}
