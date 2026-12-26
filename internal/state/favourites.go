package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/akyrey/projector/internal/fsutil"
)

const favouritesFile = "favourites.yaml"

// Favourite is a command the user marked in a registered project.
type Favourite struct {
	Project string `yaml:"project" json:"project"`
	Command string `yaml:"command" json:"command"`
}

// Favourites keeps the marked commands, in the order they were added. It is
// safe for concurrent use within a process.
type Favourites struct {
	path string
	mu   sync.Mutex
}

// NewFavourites creates a Favourites stored in dir (see DefaultDir).
func NewFavourites(dir string) *Favourites {
	return &Favourites{path: filepath.Join(dir, favouritesFile)}
}

// List returns the favourites; none when nothing was saved yet.
func (f *Favourites) List() ([]Favourite, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read()
}

// Set adds or removes a favourite. Repeating it changes nothing.
func (f *Favourites) Set(fav Favourite, on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	all, err := f.read()
	if err != nil {
		return err
	}
	if slices.Contains(all, fav) == on {
		return nil
	}
	if on {
		return f.write(append(all, fav))
	}
	return f.write(slices.DeleteFunc(all, func(other Favourite) bool { return other == fav }))
}

func (f *Favourites) read() ([]Favourite, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Favourite{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read favourites: %w", err)
	}
	all := []Favourite{}
	if err := yaml.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("parse favourites %s: %w", f.path, err)
	}
	return all, nil
}

func (f *Favourites) write(all []Favourite) error {
	data, err := yaml.Marshal(all)
	if err != nil {
		return fmt.Errorf("encode favourites: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	if err := fsutil.WriteFileAtomic(f.path, data, stateFileMode); err != nil {
		return fmt.Errorf("save favourites: %w", err)
	}
	return nil
}
