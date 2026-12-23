// Package rules holds the pigeonhole rule set and its rules.
package rules

import "github.com/terraform-linters/tflint-plugin-sdk/tflint"

// baseRule is embedded by every pigeonhole rule. Every rule is opt-in (ADR-0002) and
// reports at the severity its `severity` option chooses (see withSeverity).
type baseRule struct {
	tflint.DefaultRule
	name string
	// ruleSet is shared by the RuleSet; nil when the rule runs on its own (in tests).
	ruleSet *ruleSetState
}

func (r *baseRule) joinRuleSet(s *ruleSetState) { r.ruleSet = s }

// ruleEnabled reports whether the named rule of the same RuleSet is enabled. To skip
// blocks that another enabled rule owns (ADR-0002), use ownedElsewhere.
func (r *baseRule) ruleEnabled(name string) bool {
	return r.ruleSet != nil && r.ruleSet.enabled[name]
}

func (r *baseRule) Name() string              { return r.name }
func (r *baseRule) Enabled() bool             { return false }
func (r *baseRule) Severity() tflint.Severity { return tflint.ERROR }
func (r *baseRule) Link() string {
	return "https://github.com/UncleSamSwiss/tflint-ruleset-pigeonhole#" + r.name
}

// withSeverity returns rule as seen by TFLint, but with the given severity. TFLint
// takes each issue's severity from the rule passed to EmitIssue, and has no generic
// severity override, so rules pass this to EmitIssue.
func withSeverity(rule tflint.Rule, s tflint.Severity) tflint.Rule {
	return &severityRule{Rule: rule, severity: s}
}

type severityRule struct {
	tflint.Rule
	severity tflint.Severity
}

func (r *severityRule) Severity() tflint.Severity { return r.severity }
