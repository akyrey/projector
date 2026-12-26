package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd(d *deps) *cobra.Command {
	var verbose bool

	cmd := &cobra.Command{
		Use:   "list [command]",
		Short: "List the commands available in the current context",
		Long: `List the commands resolved for the current working directory, one per line with
their aliases. A command without a description shows what it runs ("$ ...").

Name a command (or an alias) to see its full definition, or use --verbose to
see all of them.

Commands are merged from the global config and all .projector.yaml files found
walking up from the current directory. More specific (closer) definitions win.

Examples:
  projector list
  projector list start
  projector list --verbose`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: commandNamesCompletion(d),
		RunE: func(cmd *cobra.Command, args []string) error {
			pwd, err := d.pwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			merged, err := d.loader.Load(pwd)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			entries := listEntries(merged.Commands)
			if len(args) == 1 {
				c, ok := merged.Commands[args[0]]
				if !ok {
					return fmt.Errorf("command %q not found in current context", args[0])
				}
				name := args[0]
				if c.AliasOf != "" {
					name = c.AliasOf
				}
				return renderDetails(cmd.OutOrStdout(), []listEntry{{name: name, cmd: merged.Commands[name]}})
			}

			if len(entries) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "No commands defined. Use 'projector config set' to add one.")
				return err
			}
			if verbose {
				return renderDetails(cmd.OutOrStdout(), entries)
			}
			return renderList(cmd.OutOrStdout(), entries)
		},
	}

	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show the full definition of every command")
	return cmd
}
