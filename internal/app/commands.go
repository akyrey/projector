package app

import (
	"fmt"
	"slices"
	"strings"
)

// ProjectCommand is a command of a registered project, for searching.
type ProjectCommand struct {
	Project     string   `json:"project"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Aliases     []string `json:"aliases"`
}

// Commands returns the commands of every registered project (aliases listed
// under their command), sorted by project and name. Projects whose config cannot
// be read are left out: opening them shows why.
func (a *App) Commands() ([]ProjectCommand, error) {
	projects, err := a.Projects(nil)
	if err != nil {
		return nil, fmt.Errorf("list commands: %w", err)
	}
	all := []ProjectCommand{}
	for _, p := range projects {
		merged, err := a.loader.LoadForProject(p.Dir)
		if err != nil {
			continue
		}
		for name, cmd := range merged.Commands {
			if cmd.AliasOf != "" {
				continue
			}
			all = append(all, ProjectCommand{
				Project: p.Name, Name: name, Description: cmd.Description,
				Aliases: append([]string{}, cmd.Aliases...),
			})
		}
	}
	slices.SortFunc(all, func(x, y ProjectCommand) int {
		if c := strings.Compare(x.Project, y.Project); c != 0 {
			return c
		}
		return strings.Compare(x.Name, y.Name)
	})
	return all, nil
}
