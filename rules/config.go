package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// loadSettings decodes the `rule "<name>"` block into a C and parses it with parse.
// Errors name the rule.
func loadSettings[C, S any](runner tflint.Runner, name string, parse func(C) (S, error)) (S, error) {
	var raw C
	var zero S
	if err := runner.DecodeRuleConfig(name, &raw); err != nil {
		return zero, fmt.Errorf("%s: %w", name, err)
	}
	s, err := parse(raw)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

// parseOverride parses the file of the `overrides` entry for key.
func parseOverride(key, file string) (Patterns, error) {
	p, err := parsePatterns([]string{file})
	if err != nil {
		return nil, fmt.Errorf(`"overrides": %s: %w`, key, err)
	}
	return p, nil
}

// parseSeverity parses a rule's `severity` option. Unset means error.
func parseSeverity(s string) (tflint.Severity, error) {
	switch s {
	case "", "error":
		return tflint.ERROR, nil
	case "warning":
		return tflint.WARNING, nil
	case "notice":
		return tflint.NOTICE, nil
	default:
		return tflint.ERROR, fmt.Errorf(`"severity": must be "error", "warning" or "notice", got %q`, s)
	}
}
