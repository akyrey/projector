package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/project"
	"github.com/akyrey/projector/internal/runner"
)

// ErrCrossProjectCycle is returned when cross-project depends_on entries form a cycle.
var ErrCrossProjectCycle = errors.New("cross-project cyclic dependency detected")

// RunRequest describes one invocation of a named command.
type RunRequest struct {
	// Command is the command name (or alias) to run.
	Command string

	// Projects are registered project names to run in concurrently. When
	// empty the command runs in Dir.
	Projects []string

	// Dir is the directory used when Projects is empty: the command is
	// resolved from it and runs in its project root.
	Dir string

	// ExtraArgs are appended verbatim to the resolved shell command string.
	ExtraArgs []string

	// DryRun prints the resolved commands without executing them.
	DryRun bool
}

// Run resolves req and executes it with r. Cross-project deps (^proj:cmd) run
// first, then local deps, then the command and its pending once steps.
func (a *App) Run(ctx context.Context, r *runner.Runner, req RunRequest) error {
	if len(req.Projects) == 0 {
		return a.runInDir(ctx, r, req)
	}
	return a.runInProjects(ctx, r, req)
}

// runInDir resolves req.Command from req.Dir and runs it in the project root
// (see runDir).
func (a *App) runInDir(ctx context.Context, r *runner.Runner, req RunRequest) error {
	dir, err := a.runDir(req.Dir)
	if err != nil {
		return err
	}
	merged, err := a.loader.Load(req.Dir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if _, ok := merged.Commands[req.Command]; !ok {
		return fmt.Errorf("command %q not found in current context", req.Command)
	}
	p, err := newPlan(req.Command, dir, req.Command, merged.Commands)
	if err != nil {
		return err
	}

	walk := &crossDepWalk{dryRun: req.DryRun}
	if err := a.runCrossProjectDeps(ctx, r, p.crossDeps, walk); err != nil {
		return err
	}
	return a.runPlan(ctx, r, p, req.ExtraArgs, req.DryRun)
}

// runInProjects resolves req.Command in each project and runs them
// concurrently, after all of their cross-project deps (deduplicated). A named
// project that is also such a dep runs once, as a dep.
func (a *App) runInProjects(ctx context.Context, r *runner.Runner, req RunRequest) error {
	plans := make(map[string]*plan, len(req.Projects)) // by key, so repeated names run once
	var crossDeps []crossDep
	for _, name := range req.Projects {
		p, err := a.projectPlan(name, req.Command)
		if err != nil {
			return err
		}
		p.label = name
		plans[p.key(name)] = p
		crossDeps = append(crossDeps, p.crossDeps...)
	}
	slices.SortFunc(crossDeps, func(x, y crossDep) int { return strings.Compare(x.String(), y.String()) })

	walk := &crossDepWalk{dryRun: req.DryRun, named: plans, extraArgs: req.ExtraArgs}
	if err := a.runCrossProjectDeps(ctx, r, crossDeps, walk); err != nil {
		return err
	}

	targets := make([]runner.DepTarget, 0, len(plans))
	for key, p := range plans {
		if walk.done[key] {
			continue
		}
		t, err := a.target(p, req.ExtraArgs, req.DryRun)
		if err != nil {
			return fmt.Errorf("project %q: %w", p.label, err)
		}
		targets = append(targets, runner.DepTarget{Target: t, Commands: p.commands})
	}
	return r.RunConcurrentWithDeps(ctx, targets)
}

// plan is a command resolved in one directory, ready to run.
type plan struct {
	label string // shown in output and errors
	dir   string
	name  string // command name, or alias, as requested

	// commands is the command map of dir. The commands name depends on have
	// their cross-project deps removed: those are in crossDeps.
	commands  map[string]config.Command
	crossDeps []crossDep
}

// newPlan plans commands[name], which must exist, in dir. The cross-project
// deps of its local deps are collected too, dependencies' before dependents'.
func newPlan(label, dir, name string, commands map[string]config.Command) (*plan, error) {
	p := &plan{label: label, dir: dir, name: name, commands: maps.Clone(commands)}

	visited := make(map[string]bool)
	var visit func(name string) error
	visit = func(name string) error {
		cmd, ok := commands[name]
		if !ok || visited[name] {
			return nil // the runner reports unknown deps and cycles
		}
		visited[name] = true
		cross, local, err := partitionDeps(cmd.DependsOn)
		if err != nil {
			return err
		}
		for _, dep := range local {
			if err := visit(dep); err != nil {
				return err
			}
		}
		cmd.DependsOn = local
		p.commands[name] = cmd
		p.crossDeps = append(p.crossDeps, cross...)
		return nil
	}
	if err := visit(name); err != nil {
		return nil, err
	}
	return p, nil
}

// projectPlan plans a command in a registered project, resolved from the
// project's own directory hierarchy.
func (a *App) projectPlan(projName, cmdName string) (*plan, error) {
	proj, err := a.registry.Get(projName)
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			return nil, fmt.Errorf("project %q is not registered; use 'projector project add' to register it", projName)
		}
		return nil, fmt.Errorf("get project %q: %w", projName, err)
	}
	merged, err := a.loader.LoadForProject(proj.Path)
	if err != nil {
		return nil, fmt.Errorf("load config for project %q: %w", projName, err)
	}
	if _, ok := merged.Commands[cmdName]; !ok {
		return nil, fmt.Errorf("command %q not found for project %q", cmdName, projName)
	}
	p, err := newPlan(projName+"/"+cmdName, proj.Path, cmdName, merged.Commands)
	if err != nil {
		return nil, fmt.Errorf("project %q: %w", projName, err)
	}
	return p, nil
}

// key identifies the plan's command within an invocation. Aliases share the
// key of their command.
func (p *plan) key(projName string) string {
	name := p.name
	if canonical := p.commands[name].AliasOf; canonical != "" {
		name = canonical
	}
	return projName + "\x00" + name
}

// target turns p into a runner target. Call it right before running: it reads
// which once steps are pending.
func (a *App) target(p *plan, extraArgs []string, dryRun bool) (runner.Target, error) {
	cmd := p.commands[p.name]
	followUps, err := a.onceFollowUps(p.dir, p.name, cmd)
	if err != nil {
		return runner.Target{}, err
	}
	return runner.Target{
		Name:        p.label,
		CommandName: p.name,
		Dir:         p.dir,
		Command:     cmd,
		ExtraArgs:   extraArgs,
		DryRun:      dryRun,
		FollowUps:   followUps,
	}, nil
}

// runPlan runs p's local deps, command and once steps.
func (a *App) runPlan(ctx context.Context, r *runner.Runner, p *plan, extraArgs []string, dryRun bool) error {
	t, err := a.target(p, extraArgs, dryRun)
	if err != nil {
		return err
	}
	if len(t.Command.DependsOn) == 0 {
		return r.Run(ctx, t)
	}
	return r.RunWithDeps(ctx, t, p.commands)
}

// crossDep represents a cross-project dependency parsed from a ^proj:cmd entry.
type crossDep struct {
	projName string
	cmdName  string
}

func (cd crossDep) String() string { return cd.projName + ":" + cd.cmdName }

// partitionDeps separates a DependsOn list into cross-project deps (^proj:cmd)
// and local deps (all others). Returns an error for malformed ^-entries.
func partitionDeps(dependsOn []string) (cross []crossDep, local []string, err error) {
	for _, dep := range dependsOn {
		rest, isCross := strings.CutPrefix(dep, "^")
		if !isCross {
			local = append(local, dep)
			continue
		}
		idx := strings.IndexByte(rest, ':')
		if idx < 1 || idx == len(rest)-1 {
			return nil, nil, fmt.Errorf(
				"cross-project dep %q must be in the form ^<project>:<command>", dep)
		}
		cross = append(cross, crossDep{projName: rest[:idx], cmdName: rest[idx+1:]})
	}
	return cross, local, nil
}

// crossDepWalk tracks cross-project deps during one invocation, by plan.key.
type crossDepWalk struct {
	dryRun bool

	// named holds the projects the user named; as deps they still get
	// extraArgs, since they do not run a second time.
	named     map[string]*plan
	extraArgs []string

	inProgress map[string]bool // the current recursion path, to detect cycles
	done       map[string]bool // deps that already ran: a diamond runs once
}

// runCrossProjectDeps resolves and runs each cross-project dep sequentially.
// Each dep is run in its registered project's directory, after its own
// cross-project deps.
func (a *App) runCrossProjectDeps(ctx context.Context, r *runner.Runner, deps []crossDep, walk *crossDepWalk) error {
	if walk.done == nil {
		walk.inProgress, walk.done = make(map[string]bool), make(map[string]bool)
	}
	for _, cd := range deps {
		p, err := a.projectPlan(cd.projName, cd.cmdName)
		if err != nil {
			return fmt.Errorf("cross-project dep: %w", err)
		}
		key := p.key(cd.projName)
		if walk.done[key] {
			continue
		}
		if walk.inProgress[key] {
			return fmt.Errorf("%w: %s", ErrCrossProjectCycle, cd)
		}

		walk.inProgress[key] = true
		if err := a.runCrossProjectDeps(ctx, r, p.crossDeps, walk); err != nil {
			return err
		}
		var extraArgs []string
		if walk.named[key] != nil {
			extraArgs = walk.extraArgs
		}
		if err := a.runPlan(ctx, r, p, extraArgs, walk.dryRun); err != nil {
			return fmt.Errorf("cross-project dep %q/%q: %w", cd.projName, cd.cmdName, err)
		}
		delete(walk.inProgress, key)
		walk.done[key] = true
	}
	return nil
}
