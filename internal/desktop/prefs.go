package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/akyrey/projector/internal/fsutil"
	"github.com/akyrey/projector/internal/state"
)

const prefsFile = "desktop.json"

// Prefs is what the window remembers between launches.
type Prefs struct {
	Window *Bounds `json:"window,omitempty"`
}

// PrefsPath returns where the prefs are kept: with projector's other
// machine-local state.
func PrefsPath() (string, error) {
	dir, err := state.DefaultDir()
	if err != nil {
		return "", fmt.Errorf("find state directory: %w", err)
	}
	return filepath.Join(dir, prefsFile), nil
}

// LoadPrefs returns zero prefs when the file does not exist yet.
func LoadPrefs(path string) (Prefs, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Prefs{}, nil
	}
	if err != nil {
		return Prefs{}, fmt.Errorf("read desktop prefs: %w", err)
	}
	var p Prefs
	if err := json.Unmarshal(b, &p); err != nil {
		return Prefs{}, fmt.Errorf("parse desktop prefs %s: %w", path, err)
	}
	return p, nil
}

// SavePrefs replaces the prefs file, creating its directory if needed.
func SavePrefs(path string, p Prefs) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("encode desktop prefs: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	if err := fsutil.WriteFileAtomic(path, append(b, '\n'), 0o600); err != nil {
		return fmt.Errorf("write desktop prefs: %w", err)
	}
	return nil
}
