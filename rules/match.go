package rules

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// Patterns are file patterns as configured: exact names or Go path.Match globs
// (`*`, `?`, `[...]`), matched case-sensitively against a file's basename.
type Patterns []string

// parsePatterns validates patterns, so a malformed glob is a config error instead of
// never matching.
func parsePatterns(patterns []string) (Patterns, error) {
	for _, p := range patterns {
		if strings.Contains(p, "/") {
			return nil, fmt.Errorf("pattern %q: patterns match the file name only and cannot contain /", p)
		}
		if _, err := path.Match(p, ""); err != nil {
			return nil, fmt.Errorf("pattern %q: %w", p, err)
		}
	}
	return Patterns(patterns), nil
}

// Match reports whether the basename of filename (a path as TFLint reports it, e.g.
// a DefRange.Filename) matches any of the patterns.
func (p Patterns) Match(filename string) bool {
	base := baseName(filename)
	for _, pattern := range p {
		if ok, _ := path.Match(pattern, base); ok {
			return true
		}
	}
	return false
}

// String lists the patterns for messages: "a.tf, b*.tf".
func (p Patterns) String() string { return strings.Join(p, ", ") }

// baseName is the basename of filename, a path as TFLint reports it.
func baseName(filename string) string { return path.Base(filepath.ToSlash(filename)) }
