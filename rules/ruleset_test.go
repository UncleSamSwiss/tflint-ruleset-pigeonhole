package rules_test

import (
	"slices"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

func TestRuleSet_IsNamedPigeonholeAndPrefixesItsRules(t *testing.T) {
	rs := rules.NewRuleSet("1.2.3")
	if name := rs.RuleSetName(); name != "pigeonhole" {
		t.Errorf("name = %q, want pigeonhole", name)
	}
	if v := rs.RuleSetVersion(); v != "1.2.3" {
		t.Errorf("version = %q, want 1.2.3", v)
	}
	names := rs.RuleNames()
	for _, want := range []string{"pigeonhole_block_file", "pigeonhole_resource_file"} {
		if !slices.Contains(names, want) {
			t.Errorf("rules %v do not include %s", names, want)
		}
	}
}

// ApplyGlobalConfig and ApplyConfig are what tflint calls, in this order, before it
// runs the rules.
func applyConfig(t *testing.T, rs *rules.RuleSet, config *tflint.Config) {
	t.Helper()
	if err := rs.ApplyGlobalConfig(config); err != nil {
		t.Fatal(err)
	}
	if err := rs.ApplyConfig(&hclext.BodyContent{}); err != nil {
		t.Fatal(err)
	}
}

func TestRuleSet_RulesAreDisabledByDefault(t *testing.T) {
	rs := rules.NewRuleSet("0.0.0")
	applyConfig(t, rs, &tflint.Config{Rules: map[string]*tflint.RuleConfig{}})
	if len(rs.EnabledRules) != 0 {
		names := []string{}
		for _, r := range rs.EnabledRules {
			names = append(names, r.Name())
		}
		t.Errorf("enabled without a rule block: %v", names)
	}
}

func TestRuleSet_RuleBlockEnablesARule(t *testing.T) {
	rs := rules.NewRuleSet("0.0.0")
	applyConfig(t, rs, &tflint.Config{Rules: map[string]*tflint.RuleConfig{
		"pigeonhole_block_file": {Name: "pigeonhole_block_file", Enabled: true},
	}})
	if len(rs.EnabledRules) != 1 || rs.EnabledRules[0].Name() != "pigeonhole_block_file" {
		t.Errorf("enabled rules = %v, want pigeonhole_block_file", rs.EnabledRules)
	}
}

func TestRuleSet_ResourceFileIsEnabledOnlyByItsRuleBlock(t *testing.T) {
	rs := rules.NewRuleSet("0.0.0")
	applyConfig(t, rs, &tflint.Config{Rules: map[string]*tflint.RuleConfig{
		"pigeonhole_resource_file": {Name: "pigeonhole_resource_file", Enabled: true},
	}})
	if len(rs.EnabledRules) != 1 || rs.EnabledRules[0].Name() != "pigeonhole_resource_file" {
		t.Errorf("enabled rules = %v, want pigeonhole_resource_file", rs.EnabledRules)
	}
}
