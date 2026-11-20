package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/config"
)

const commentedConfig = `# Global projector config
projects:
  # the API service
  api:
    path: /src/api # main checkout
  web:
    path: /src/web
commands:
  build:
    cmd: make build # keep in sync with CI
`

func TestSaveFile_PreservesCommentsAndKeyOrder(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(commentedConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	delete(cfg.Projects, "web")
	cfg.Projects["lib"] = config.Project{Path: "/src/lib"}

	// Act
	if err := config.SaveFile(path, cfg); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}

	// Assert
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"# Global projector config", "# the API service", "# main checkout", "# keep in sync with CI"} {
		if !strings.Contains(text, want) {
			t.Errorf("comment %q lost; file:\n%s", want, text)
		}
	}
	if strings.Contains(text, "/src/web") {
		t.Errorf("removed project still present; file:\n%s", text)
	}
	if strings.Index(text, "projects:") > strings.Index(text, "commands:") {
		t.Errorf("top-level key order changed; file:\n%s", text)
	}
	if strings.Index(text, "api:") > strings.Index(text, "lib:") {
		t.Errorf("existing keys should stay before new ones; file:\n%s", text)
	}
	reloaded, err := config.LoadFile(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if reloaded.Projects["lib"].Path != "/src/lib" || reloaded.Projects["api"].Path != "/src/api" || len(reloaded.Projects) != 2 {
		t.Errorf("reloaded projects = %+v", reloaded.Projects)
	}
}

func TestSaveFile_WritesThroughSymlink(t *testing.T) {
	// Arrange: dotfiles setups often symlink the global config.
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles-config.yaml")
	if err := os.WriteFile(target, []byte(commentedConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// Act
	if err := config.SaveFile(link, &config.Config{Projects: map[string]config.Project{"x": {Path: "/x"}}}); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}

	// Assert
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink was replaced by a regular file")
	}
	cfg, err := config.LoadFile(target)
	if err != nil || cfg.Projects["x"].Path != "/x" {
		t.Errorf("target not updated: cfg=%+v err=%v", cfg, err)
	}
}

func TestSaveFile_LeavesNoTempFilesAndKeepsMode(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	// Act
	if err := config.SaveFile(path, &config.Config{Projects: map[string]config.Project{"x": {Path: "/x"}}}); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}

	// Assert
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("dir entries = %v, want only config.yaml", entries)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("mode = %o, want 644", got)
	}
}
