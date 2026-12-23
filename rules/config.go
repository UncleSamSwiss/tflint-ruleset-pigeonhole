package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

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
