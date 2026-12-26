package cli

import (
	"github.com/spf13/cobra"

	"github.com/akyrey/projector/internal/desktop"
)

func newDesktopCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "desktop",
		Short: "Open the desktop app",
		Long: `Open the dashboard in its own window. No port is opened.

Commands get the environment of your login shell, started in the project's
directory. Quitting stops the ones still running.

Only binaries built with ` + "`make desktop`" + ` include the window.`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return desktop.Run(version) },
	}
}
