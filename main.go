// Command tflint-ruleset-pigeonhole is a TFLint plugin that enforces which file each
// Terraform block lives in.
package main

import (
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

// version is overridden at release time via -ldflags "-X main.version=...".
var version = "0.1.0"

func main() {
	plugin.Serve(&plugin.ServeOpts{RuleSet: rules.NewRuleSet(version)})
}
