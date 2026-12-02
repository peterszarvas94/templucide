package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// DefaultPath is the default manifest filename.
const DefaultPath = "templucide.json"

// Manifest defines the templucide configuration and managed icon set.
type Manifest struct {
	Output   string   `json:"output"`
	Package  string   `json:"package"`
	Lucide   string   `json:"lucide"`
	Registry bool     `json:"registry,omitempty"`
	Icons    []string `json:"icons"`
}

// Load reads and validates a manifest from path.
func Load(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config %s not found (run `templucide init` or `templucide migrate <dir>`)", path)
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	m.Normalize()
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return &m, nil
}

// Save normalizes, validates, and writes the manifest as formatted JSON.
func Save(path string, m *Manifest) error {
	m.Normalize()
	if err := m.Validate(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')

	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create config directory: %w", err)
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	return nil
}

// Normalize trims fields, defaults package name, and deduplicates/sorts icons.
func (m *Manifest) Normalize() {
	m.Output = strings.TrimSpace(m.Output)
	m.Package = strings.TrimSpace(m.Package)
	m.Lucide = strings.TrimPrefix(strings.TrimSpace(m.Lucide), "v")

	if m.Package == "" && m.Output != "" {
		m.Package = InferPackageName(m.Output)
	}

	m.Icons = NormalizeIcons(m.Icons)
}

// Validate checks that required manifest fields are present and valid.
func (m *Manifest) Validate() error {
	if m.Output == "" {
		return errors.New("output directory is required")
	}
	if m.Package == "" {
		return errors.New("package name is required")
	}
	if !isValidGoIdent(m.Package) {
		return fmt.Errorf("invalid Go package name %q", m.Package)
	}
	if m.Lucide == "" {
		return errors.New("lucide version is required")
	}
	return nil
}

// NormalizeIcons lowercases, trims, deduplicates, and sorts icon names.
// Always returns a non-nil slice.
func NormalizeIcons(names []string) []string {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		clean := strings.ToLower(strings.TrimSpace(name))
		if clean == "" {
			continue
		}
		set[clean] = struct{}{}
	}
	if len(set) == 0 {
		return []string{}
	}
	return slices.Sorted(maps.Keys(set))
}

// InferPackageName derives a valid Go package identifier from an output directory path.
func InferPackageName(outputDir string) string {
	cleaned := filepath.Clean(outputDir)
	if cleaned == "." || cleaned == string(filepath.Separator) {
		if abs, err := filepath.Abs(cleaned); err == nil {
			cleaned = abs
		}
	}

	base := strings.ToLower(filepath.Base(cleaned))
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9' && b.Len() > 0:
			b.WriteRune(r)
		case r == '_' && b.Len() > 0:
			b.WriteRune(r)
		}
	}

	pkg := b.String()
	if pkg == "" || !isValidGoIdent(pkg) {
		return "icons"
	}
	return pkg
}

func isValidGoIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
	}
	return true
}
