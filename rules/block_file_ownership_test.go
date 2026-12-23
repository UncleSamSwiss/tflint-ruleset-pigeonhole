package rules_test

import (
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

// runEnabledRules configures a RuleSet the way tflint does, with the named rules
// enabled, and runs each of them over files.
func runEnabledRules(t *testing.T, files map[string]string, enabled ...string) []ruletest.Issue {
	t.Helper()
	rs := rules.NewRuleSet("0.0.0")
	config := &tflint.Config{Rules: map[string]*tflint.RuleConfig{}}
	for _, name := range enabled {
		config.Rules[name] = &tflint.RuleConfig{Name: name, Enabled: true}
	}
	applyConfig(t, rs, config)
	var got []ruletest.Issue
	for _, rule := range rs.EnabledRules {
		issues, err := ruletest.Run(t, rule, files)
		if err != nil {
			t.Fatalf("%s: %s", rule.Name(), err)
		}
		got = append(got, issues...)
	}
	return got
}

func TestBlockFile_LeavesDataToResourceFileWhileItIsEnabled(t *testing.T) {
	got := runEnabledRules(t, map[string]string{
		".tflint.hcl": blockFileConfig(`files = { data = ["data.tf"] }`) + `
rule "pigeonhole_resource_file" {
  enabled = true
}`,
		"main.tf": `data "azurerm_client_config" "current" {}`,
	}, blockFile, rules.ResourceFileRuleName)
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     rules.ResourceFileRuleName,
		Severity: tflint.ERROR,
		Message:  `data "azurerm_client_config" "current" must be in data_azurerm.tf`,
		Range:    ruletest.Range("main.tf", 1, 1, 39),
	}}, got)
}

const resourceAndDataFiles = `files = {
  resource = ["resources.tf"]
  data     = ["data.tf"]
}`

const misplacedResourceAndData = `resource "null_resource" "a" {}
data "http" "b" {}
`

func TestBlockFile_ChecksResourceAndDataWhileResourceFileIsDisabled(t *testing.T) {
	got := runEnabledRules(t, map[string]string{
		".tflint.hcl": blockFileConfig(resourceAndDataFiles) + `
rule "pigeonhole_resource_file" {
  enabled = false
}`,
		"main.tf": misplacedResourceAndData,
	}, blockFile)
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "resource block must be in one of: resources.tf",
		Range:    ruletest.Range("main.tf", 1, 1, 29),
	}, {
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "data block must be in one of: data.tf",
		Range:    ruletest.Range("main.tf", 2, 1, 16),
	}}, got)
}

func TestBlockFile_ChecksTheKindsResourceFileLeavesOut(t *testing.T) {
	got := runEnabledRules(t, map[string]string{
		".tflint.hcl": blockFileConfig(resourceAndDataFiles) + `
rule "pigeonhole_resource_file" {
  enabled = true
  blocks  = ["resource"]
}`,
		"main.tf": misplacedResourceAndData,
	}, blockFile, rules.ResourceFileRuleName)
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     rules.ResourceFileRuleName,
		Severity: tflint.ERROR,
		Message:  `resource "null_resource" "a" must be in null_resources.tf`,
		Range:    ruletest.Range("main.tf", 1, 1, 29),
	}, {
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "data block must be in one of: data.tf",
		Range:    ruletest.Range("main.tf", 2, 1, 16),
	}}, got)
}
