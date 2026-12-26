package cli

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/fatih/color"

	"github.com/akyrey/projector/internal/config"
)

const (
	// maxListNameWidth caps the name column of `projector list`, so one long
	// name does not push every summary away; longer names overflow it.
	maxListNameWidth = 32

	// maxListCmdWidth is how much of a shell command stands in for a missing
	// description.
	maxListCmdWidth = 70

	// detailLabelWidth fits the longest detail label ("preconditions").
	detailLabelWidth = 13
)

var (
	listNameColor = color.New(color.FgCyan, color.Bold)
	listDimColor  = color.New(color.Faint)
)

// listEntry is a command as listed: its name, its aliases and its definition.
type listEntry struct {
	name    string
	aliases []string
	cmd     config.Command
}

// listEntries returns the commands sorted by name, with aliases folded into
// the command they stand for.
func listEntries(commands map[string]config.Command) []listEntry {
	entries := make([]listEntry, 0, len(commands))
	for name, cmd := range commands {
		if canonicalName(commands, name) != name {
			continue
		}
		var aliases []string
		for _, alias := range cmd.Aliases {
			if alias != name && canonicalName(commands, alias) == name {
				aliases = append(aliases, alias)
			}
		}
		sort.Strings(aliases)
		entries = append(entries, listEntry{name: name, aliases: slices.Compact(aliases), cmd: cmd})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	return entries
}

// canonicalName returns the command name stands for when it is an alias, or
// name itself. An alias its command no longer declares (a closer config
// redefined the command) runs a different definition, so it counts as its own.
func canonicalName(commands map[string]config.Command, name string) string {
	target := commands[name].AliasOf
	if target != "" && slices.Contains(commands[target].Aliases, name) {
		return target
	}
	return name
}

// renderList prints one line per command: name, aliases and a summary.
func renderList(w io.Writer, entries []listEntry) error {
	width := 0
	for _, e := range entries {
		if n := utf8.RuneCountInString(e.label()); n <= maxListNameWidth {
			width = max(width, n)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Available commands (%d):\n\n", len(entries))
	for _, e := range entries {
		pad := max(width-utf8.RuneCountInString(e.label()), 0)
		fmt.Fprintf(&b, "  %s%s  %s\n", e.coloredLabel(), strings.Repeat(" ", pad), e.summary())
	}
	hint := "Run 'projector list <command>' for details, or 'projector list -v' for all of them."
	fmt.Fprintf(&b, "\n%s\n", listDimColor.Sprint(hint))

	_, err := io.WriteString(w, b.String())
	return err
}

// renderDetails prints the full definition of each entry.
func renderDetails(w io.Writer, entries []listEntry) error {
	blocks := make([]string, len(entries))
	for i, e := range entries {
		blocks[i] = e.details()
	}
	_, err := io.WriteString(w, strings.Join(blocks, "\n"))
	return err
}

func (e listEntry) label() string { return e.name + e.aliasSuffix() }

func (e listEntry) coloredLabel() string {
	return listNameColor.Sprint(e.name) + listDimColor.Sprint(e.aliasSuffix())
}

func (e listEntry) aliasSuffix() string {
	if len(e.aliases) == 0 {
		return ""
	}
	return " (" + strings.Join(e.aliases, ", ") + ")"
}

// summary is the description, or what the command runs when it has none.
func (e listEntry) summary() string {
	switch {
	case e.cmd.Description != "":
		return firstLine(e.cmd.Description)
	case !e.cmd.Cmd.IsEmpty():
		return listDimColor.Sprint("$ " + truncate(firstLine(e.cmd.Cmd.String()), maxListCmdWidth))
	case len(e.cmd.DependsOn) > 0:
		return listDimColor.Sprint("runs " + strings.Join(e.cmd.DependsOn, ", "))
	default:
		return listDimColor.Sprint("(no command)")
	}
}

// details lists every field that is set, labelled with its config key.
func (e listEntry) details() string {
	var b strings.Builder
	fmt.Fprintln(&b, e.coloredLabel())
	if e.cmd.Description != "" {
		fmt.Fprintf(&b, "  %s\n\n", indentLines(e.cmd.Description, 2))
	}

	env := make([]string, 0, len(e.cmd.Env))
	for k, v := range e.cmd.Env {
		env = append(env, k+"="+v)
	}
	sort.Strings(env)

	once := make([]string, len(e.cmd.Once))
	for i, step := range e.cmd.Once {
		once[i] = step.ID + ": " + step.Cmd.String()
		if step.Description != "" {
			once[i] += " (" + step.Description + ")"
		}
	}

	writeField(&b, "cmd", e.cmd.Cmd.Values())
	writeField(&b, "env", env)
	writeField(&b, "preconditions", e.cmd.Preconditions)
	writeField(&b, "depends_on", e.cmd.DependsOn)
	writeField(&b, "once", once)
	return b.String()
}

// writeField prints values one per line, the first next to label.
func writeField(b *strings.Builder, label string, values []string) {
	for i, v := range values {
		if i > 0 {
			label = ""
		}
		padded := fmt.Sprintf("%-*s", detailLabelWidth, label)
		fmt.Fprintf(b, "  %s  %s\n", listDimColor.Sprint(padded), indentLines(v, detailLabelWidth+4))
	}
}

// indentLines indents every line of s but the first by n spaces.
func indentLines(s string, n int) string {
	return strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n"+strings.Repeat(" ", n))
}

// firstLine returns the first line of s, marking that more follow.
func firstLine(s string) string {
	first, rest, _ := strings.Cut(strings.TrimSpace(s), "\n")
	if rest == "" {
		return first
	}
	return first + " …"
}

// truncate shortens s to limit runes, ending in "…" when cut.
func truncate(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit-1]) + "…"
}
