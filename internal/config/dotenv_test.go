package config_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akyrey/projector/internal/config"
)

func writeDotEnv(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o644); err != nil {
		t.Fatalf("write .env: %v", err)
	}
}

func TestLoadDotEnv_MissingFile(t *testing.T) {
	m, err := config.LoadDotEnv(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}

func TestLoadDotEnv_BasicParsing(t *testing.T) {
	dir := t.TempDir()
	writeDotEnv(t, dir, `
# comment line
FOO=bar
BAZ=qux

EMPTY=
`)

	m, err := config.LoadDotEnv(dir)
	if err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}

	cases := map[string]string{
		"FOO":   "bar",
		"BAZ":   "qux",
		"EMPTY": "",
	}
	for k, want := range cases {
		if got := m[k]; got != want {
			t.Errorf("key %q: want %q, got %q", k, want, got)
		}
	}
	if _, ok := m["# comment line"]; ok {
		t.Error("comment line should not be parsed as a key")
	}
}

func TestLoadDotEnv_QuotedValues(t *testing.T) {
	dir := t.TempDir()
	writeDotEnv(t, dir, `
DOUBLE="hello world"
SINGLE='foo bar'
UNQUOTED=plain
`)

	m, err := config.LoadDotEnv(dir)
	if err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}

	if got := m["DOUBLE"]; got != "hello world" {
		t.Errorf("DOUBLE: want %q, got %q", "hello world", got)
	}
	if got := m["SINGLE"]; got != "foo bar" {
		t.Errorf("SINGLE: want %q, got %q", "foo bar", got)
	}
	if got := m["UNQUOTED"]; got != "plain" {
		t.Errorf("UNQUOTED: want %q, got %q", "plain", got)
	}
}

func TestLoadDotEnv_InvalidLine(t *testing.T) {
	dir := t.TempDir()
	writeDotEnv(t, dir, "NODEQUAL\n")

	_, err := config.LoadDotEnv(dir)
	if err == nil {
		t.Error("expected error for line without '=', got nil")
	}
}

func TestMergeEnv_OverridePrecedence(t *testing.T) {
	base := map[string]string{"A": "base-a", "B": "base-b"}
	override := map[string]string{"B": "override-b", "C": "override-c"}

	result := config.MergeEnv(base, override)

	if result["A"] != "base-a" {
		t.Errorf("A: want base-a, got %q", result["A"])
	}
	if result["B"] != "override-b" {
		t.Errorf("B: want override-b (override wins), got %q", result["B"])
	}
	if result["C"] != "override-c" {
		t.Errorf("C: want override-c, got %q", result["C"])
	}
}

func TestLoadDotEnvFile_ErrorDoesNotLeakTheLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vars")
	if err := os.WriteFile(path, []byte("A=1\nhunter2-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := config.LoadDotEnvFile(path)
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want it to name line 2", err)
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error leaks the line: %v", err)
	}
}

func TestLoadDotEnvFile_MultiLineValues(t *testing.T) {
	tests := map[string]struct {
		content string
		want    map[string]string
	}{
		"double quotes": {
			"KEY=\"-----BEGIN-----\nab+c==\n\n# not a comment\n-----END-----\"\nNEXT=1\n",
			map[string]string{"KEY": "-----BEGIN-----\nab+c==\n\n# not a comment\n-----END-----", "NEXT": "1"},
		},
		"single quotes, double quotes inside": {
			"JSON='{\n  \"a\": \"b\"\n}'\nNEXT=1",
			map[string]string{"JSON": "{\n  \"a\": \"b\"\n}", "NEXT": "1"},
		},
		"escaped quote does not close": {
			"A=\"x\ny \\\" z\nend\"\n",
			map[string]string{"A": "x\ny \\\" z\nend"},
		},
		"indentation kept, comment after closing quote": {
			"A=\"\n  x  \n\" # note\nNEXT=1\n",
			map[string]string{"A": "\n  x  \n", "NEXT": "1"},
		},
		"windows line endings": {
			"A=\"x\r\ny\"\r\nNEXT=1\r\n",
			map[string]string{"A": "x\ny", "NEXT": "1"},
		},
		"stray quote does not swallow the next variables": {
			"A=\"abc\nB=\"x\"\nC=1\n",
			map[string]string{"A": "\"abc", "B": "x", "C": "1"},
		},
		"quote never closed": {
			"A='abc\nB=1\n",
			map[string]string{"A": "'abc", "B": "1"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "vars")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := config.LoadDotEnvFile(path)
			if err != nil {
				t.Fatalf("LoadDotEnvFile: %v", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("got %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestLoadDotEnvFile_ErrorAfterMultiLineValueNamesTheRightLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vars")
	if err := os.WriteFile(path, []byte("A=\"x\ny\"\nbroken\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.LoadDotEnvFile(path); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("err = %v, want it to name line 3", err)
	}
}
