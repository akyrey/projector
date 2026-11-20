package fsutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akyrey/projector/internal/fsutil"
)

func TestWriteFileAtomic(t *testing.T) {
	tests := []struct {
		name     string
		existing string // initial content; "" means the file does not exist
		perm     os.FileMode
	}{
		{name: "creates a new file", perm: 0o600},
		{name: "replaces an existing file", existing: "old", perm: 0o644},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			dir := t.TempDir()
			path := filepath.Join(dir, "f.yaml")
			if tt.existing != "" {
				if err := os.WriteFile(path, []byte(tt.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			// Act
			if err := fsutil.WriteFileAtomic(path, []byte("new"), tt.perm); err != nil {
				t.Fatalf("WriteFileAtomic: %v", err)
			}

			// Assert
			got, err := os.ReadFile(path)
			if err != nil || string(got) != "new" {
				t.Errorf("content = %q, %v; want %q", got, err, "new")
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != tt.perm {
				t.Errorf("mode = %o, want %o", info.Mode().Perm(), tt.perm)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Errorf("dir entries = %v (%v), want only the file", entries, err)
			}
		})
	}
}

func TestWriteFileAtomic_KeepsSymlink(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// Act
	if err := fsutil.WriteFileAtomic(link, []byte("new"), 0o644); err != nil {
		t.Fatalf("WriteFileAtomic: %v", err)
	}

	// Assert
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link replaced or missing: %v", err)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "new" {
		t.Errorf("target = %q, %v; want %q", got, err, "new")
	}
}

func TestWriteFileAtomic_MissingDirFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "f.yaml")
	if err := fsutil.WriteFileAtomic(path, []byte("x"), 0o644); err == nil {
		t.Error("expected an error for a missing parent dir")
	}
}
