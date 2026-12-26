package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/config"
)

func TestRunFilter_NoMatchFailsWithoutRunning(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	cfg := &config.Config{Commands: map[string]config.Command{"deploy": {Cmd: config.NewStringOrList("touch " + marker)}}}
	if err := config.SaveFile(filepath.Join(dir, config.LocalConfigName), cfg); err != nil {
		t.Fatal(err)
	}

	err := execute(t, filepath.Join(t.TempDir(), "global.yaml"), "run", "deploy", "--pwd", dir, "-f", "nope-*")
	if err == nil || !strings.Contains(err.Error(), "nope-*") {
		t.Errorf("err = %v, want it to name the pattern", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("command ran in the current directory")
	}
}
