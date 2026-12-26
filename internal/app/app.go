// Package app holds the use cases shared by the CLI and the web server:
// running commands (with cross-project deps and once steps), listing
// projects, and counting pending once steps.
package app

import (
	"context"
	"fmt"
	"io"
	"sort"
	"sync"

	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/project"
	"github.com/akyrey/projector/internal/runner"
	"github.com/akyrey/projector/internal/state"
	"github.com/akyrey/projector/internal/status"
)

// App wires config loading, the project registry and machine-local state.
// It is safe for concurrent use.
type App struct {
	loader   *config.Loader
	registry *project.Registry

	// state holds applied once steps; created on first use.
	state lazyStore

	// favourites opens the marked commands on first use.
	favourites func() (*state.Favourites, error)

	// infoSlots bounds info commands running at once.
	infoSlots chan struct{}

	// environ, if set, returns the base environment for background commands in
	// a directory.
	environ Environ
}

// Environ returns the environment commands run from dir start with.
type Environ func(ctx context.Context, dir string) []string

// Option configures an App.
type Option func(*App)

// WithEnviron sets the environment of commands run through BackgroundRunner.
// By default they inherit projector's own.
func WithEnviron(environ Environ) Option { return func(a *App) { a.environ = environ } }

// New creates an App backed by loader.
func New(loader *config.Loader, opts ...Option) *App {
	a := &App{
		loader:     loader,
		registry:   project.NewRegistry(loader),
		favourites: sync.OnceValues(openFavourites),
		infoSlots:  make(chan struct{}, maxInfoConcurrency),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

func openFavourites() (*state.Favourites, error) {
	dir, err := state.DefaultDir()
	if err != nil {
		return nil, fmt.Errorf("resolve state dir: %w", err)
	}
	return state.NewFavourites(dir), nil
}

// BackgroundRunner returns a runner for commands without a terminal: they get
// no stdin, write to out, and run in their own process group, so cancelling ctx
// stops the whole tree. Use one per run: it looks up the environment of each
// directory once.
func (a *App) BackgroundRunner(ctx context.Context, out io.Writer) *runner.Runner {
	opts := []runner.Option{runner.WithProcessGroup()}
	if a.environ != nil {
		var mu sync.Mutex
		byDir := make(map[string][]string)
		opts = append(opts, runner.WithEnviron(func(dir string) []string {
			mu.Lock()
			defer mu.Unlock()
			env, ok := byDir[dir]
			if !ok {
				env = a.environ(ctx, dir)
				byDir[dir] = env
			}
			return env
		}))
	}
	return runner.New(nil, out, out, opts...)
}

// Favourites returns the commands the user marked.
func (a *App) Favourites() ([]state.Favourite, error) {
	f, err := a.favourites()
	if err != nil {
		return nil, err
	}
	return f.List()
}

// SetFavourite marks a command, or removes its mark.
func (a *App) SetFavourite(fav state.Favourite, on bool) error {
	f, err := a.favourites()
	if err != nil {
		return err
	}
	return f.Set(fav, on)
}

// Loader returns the config loader.
func (a *App) Loader() *config.Loader { return a.loader }

// Registry returns the project registry.
func (a *App) Registry() *project.Registry { return a.registry }

// Projects resolves the named projects, or all registered ones sorted by name.
// An unknown name yields project.ErrNotFound.
func (a *App) Projects(names []string) ([]status.Project, error) {
	all, err := a.registry.List()
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	if len(names) == 0 {
		for name := range all {
			names = append(names, name)
		}
		sort.Strings(names)
	}

	projects := make([]status.Project, 0, len(names))
	for _, name := range names {
		p, ok := all[name]
		if !ok {
			return nil, fmt.Errorf("project %q: %w", name, project.ErrNotFound)
		}
		projects = append(projects, status.Project{Name: name, Dir: p.Path})
	}
	return projects, nil
}

// PendingOnceCount counts the once steps not yet applied in dir, across all
// commands resolved for it (aliases excluded).
func (a *App) PendingOnceCount(dir string) (int, error) {
	merged, err := a.loader.LoadForProject(dir)
	if err != nil {
		return 0, fmt.Errorf("load config: %w", err)
	}
	total := 0
	for name, cmd := range merged.Commands {
		if cmd.AliasOf != "" {
			continue // counted under its canonical name
		}
		pending, err := a.PendingOnceSteps(dir, name, cmd)
		if err != nil {
			return 0, err
		}
		total += len(pending)
	}
	return total, nil
}
