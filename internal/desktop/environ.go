package desktop

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/shellenv"
)

// UseShellEnvironment gives this process the environment of the user's
// terminal, so that it finds git and docker and honours variables such as
// XDG_CONFIG_HOME. The returned function does the same for the commands run in
// a directory: tool versions may differ by project. It falls back to the
// process environment when the shell cannot be read.
func UseShellEnvironment(ctx context.Context) (app.Environ, error) {
	launch := os.Environ()
	forDir := func(ctx context.Context, dir string) []string {
		env, err := shellenv.Load(ctx, dir, launch)
		if err != nil {
			slog.Warn("using the app's environment for commands", "dir", dir, "err", err)
			return os.Environ()
		}
		return env
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return forDir, fmt.Errorf("find home directory: %w", err)
	}
	env, err := shellenv.Load(ctx, home, launch)
	if err != nil {
		return forDir, err
	}
	for _, entry := range env {
		key, value, _ := strings.Cut(entry, "=")
		if err := os.Setenv(key, value); err != nil {
			return forDir, fmt.Errorf("set %s: %w", key, err)
		}
	}
	return forDir, nil
}
