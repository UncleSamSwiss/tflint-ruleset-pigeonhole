package rules

import (
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// RuleSetName is the plugin name used in `plugin "pigeonhole" { ... }`. Every rule
// name starts with RuleSetName + "_".
const RuleSetName = "pigeonhole"

// RuleSet is the pigeonhole rule set. In ApplyConfig it records which rules are
// enabled and shares that with every rule (see ruleSetState), so a rule can leave
// blocks to the rule that owns them while that rule is enabled (ADR-0002).
type RuleSet struct {
	tflint.BuiltinRuleSet
	state *ruleSetState
}

// ruleSetState is what the RuleSet shares with its rules.
type ruleSetState struct {
	enabled map[string]bool
}

// ruleSetMember is implemented by every rule embedding baseRule.
type ruleSetMember interface {
	joinRuleSet(*ruleSetState)
}

// NewRuleSet returns the rule set with all pigeonhole rules. New rules are added here.
func NewRuleSet(version string) *RuleSet {
	return newRuleSet(version,
		NewBlockFileRule(),
		NewChildModuleDirRule(),
		NewManifestFileRule(),
		NewResourceFileRule(),
	)
}

func newRuleSet(version string, rules ...tflint.Rule) *RuleSet {
	rs := &RuleSet{
		BuiltinRuleSet: tflint.BuiltinRuleSet{Name: RuleSetName, Version: version, Rules: rules},
		state:          &ruleSetState{enabled: map[string]bool{}},
	}
	for _, rule := range rules {
		if m, ok := rule.(ruleSetMember); ok {
			m.joinRuleSet(rs.state)
		}
	}
	return rs
}

// ApplyConfig is called by tflint after ApplyGlobalConfig has set EnabledRules from
// the `rule` blocks. content is the plugin block, which has no options of its own;
// rule options are read by each rule at Check time.
func (rs *RuleSet) ApplyConfig(content *hclext.BodyContent) error {
	enabled := map[string]bool{}
	for _, r := range rs.EnabledRules {
		enabled[r.Name()] = true
	}
	rs.state.enabled = enabled
	return nil
}
