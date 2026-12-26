package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DotEnvName is the filename searched for in each project directory.
const DotEnvName = ".env"

// LoadDotEnv reads a .env file from dir and returns a map of key→value pairs.
// Lines beginning with # (after trimming whitespace) and blank lines are ignored.
// Inline comments (# after value) are NOT stripped — the full value after = is used,
// which matches how most shells treat .env files.
// A quoted value may span several lines (e.g. a private key or JSON).
//
// Returns an empty map (not an error) when the file does not exist.
func LoadDotEnv(dir string) (map[string]string, error) {
	path := filepath.Join(dir, DotEnvName)
	return LoadDotEnvFile(path)
}

// LoadDotEnvFile reads the .env file at the given path and returns a key→value map.
// Returns an empty map (not an error) when the file does not exist.
func LoadDotEnvFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	result := make(map[string]string)
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		// Skip blank lines and comments.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Require KEY=VALUE format.
		idx := strings.IndexByte(line, '=')
		if idx < 1 {
			// Never quote the line: it may hold (part of) a secret.
			return nil, fmt.Errorf("%s line %d: expected KEY=VALUE", path, i+1)
		}
		key := strings.TrimSpace(line[:idx])

		_, raw, _ := strings.Cut(lines[i], "=")
		if val, extra, ok := multiLineValue(raw, lines[i+1:]); ok {
			result[key] = val
			i += extra
			continue
		}

		// Strip optional surrounding quotes (single or double) if balanced.
		result[key] = stripQuotes(line[idx+1:])
	}
	return result, nil
}

// multiLineValue reads a quoted value that starts in first (the text after
// "=") and closes in one of the following lines. It returns the text between
// the quotes, as written, and how many following lines it uses.
//
// ok is false when the value is not one: it is unquoted, closes on its own
// line, or its next quote does not end a line. The latter is a stray quote,
// which must not swallow the variables after it.
func multiLineValue(first string, following []string) (val string, extra int, ok bool) {
	if first == "" || (first[0] != '"' && first[0] != '\'') {
		return "", 0, false
	}
	quote := first[0]
	if closingQuote(first[1:], quote) >= 0 {
		return "", 0, false
	}

	parts := []string{first[1:]}
	for i, line := range following {
		end := closingQuote(line, quote)
		if end < 0 {
			parts = append(parts, line)
			continue
		}
		if rest := strings.TrimSpace(line[end+1:]); rest != "" && rest[0] != '#' {
			return "", 0, false
		}
		return strings.Join(append(parts, line[:end]), "\n"), i + 1, true
	}
	return "", 0, false
}

// closingQuote returns the index of the first quote in s, or -1. In a
// double-quoted value a backslash escapes the next character.
func closingQuote(s string, quote byte) int {
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && quote == '"':
			i++
		case s[i] == quote:
			return i
		}
	}
	return -1
}

// MergeEnv merges base and override maps, returning a new map where override
// values take precedence over base values for the same key.
func MergeEnv(base, override map[string]string) map[string]string {
	if len(base) == 0 && len(override) == 0 {
		return nil
	}
	result := make(map[string]string, len(base)+len(override))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range override {
		result[k] = v
	}
	return result
}

// stripQuotes removes surrounding single or double quotes from s if they match.
func stripQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') ||
			(s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
