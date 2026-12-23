package rules_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

const childModuleDir = "pigeonhole_child_module_dir"

func childModuleDirConfig(body string) string {
	return "rule \"pigeonhole_child_module_dir\" {\n  enabled = true\n" + body + "\n}\n"
}

func TestChildModuleDir_IsAnOptInRuleOfTheRuleSet(t *testing.T) {
	rs := rules.NewRuleSet("0.0.0")
	if !slices.Contains(rs.RuleNames(), childModuleDir) {
		t.Fatalf("rules %v do not include %s", rs.RuleNames(), childModuleDir)
	}
	applyConfig(t, rs, &tflint.Config{Rules: map[string]*tflint.RuleConfig{}})
	for _, r := range rs.EnabledRules {
		if r.Name() == childModuleDir {
			t.Errorf("%s is enabled without a rule block", childModuleDir)
		}
	}
}

func TestChildModuleDir_ReportsChildModuleOutsideModulesDir(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(""),
		"modules.tf": `
module "ok" {
  source = "./modules/ok"
}
module "flat" {
  source = "./flat"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "./flat" must be in ./modules/<name>`,
		Range:    ruletest.Range("modules.tf", 6, 3, 20),
	}}, got)
}

func TestChildModuleDir_RequiresExactlyOneLevelBelowParentDir(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(""),
		"modules.tf": `
module "subnet" {
  source = "./modules/network/subnet"
}
module "parent" {
  source = "./modules"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "./modules/network/subnet" must be in ./modules/<name>`,
		Range:    ruletest.Range("modules.tf", 3, 3, 38),
	}, {
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "./modules" must be in ./modules/<name>`,
		Range:    ruletest.Range("modules.tf", 6, 3, 23),
	}}, got)
}

func TestChildModuleDir_AllowsSeveralLabelsToShareOneChildModule(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(""),
		"modules.tf": `
module "east" {
  source = "./modules/region"
}
module "west" {
  source = "./modules/region/"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, nil, got)
}

func TestChildModuleDir_StrictModeRequiresTheCallingModulesOwnParentDir(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(""),
		"modules.tf": `
module "sibling" {
  source = "../sibling/modules/x"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "../sibling/modules/x" must be in ./modules/<name>`,
		Range:    ruletest.Range("modules.tf", 3, 3, 34),
	}}, got)
}

func TestChildModuleDir_LooseModeOnlyRequiresTheDirectoryAboveToBeParentDir(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(`require_own_parent = false`),
		"modules.tf": `
module "sibling" {
  source = "../sibling/modules/x"
}
module "own" {
  source = "./modules/x"
}
module "flat" {
  source = "./x"
}
module "nested" {
  source = "./modules/a/b"
}
`,
		// Called from modules/caller, ../x is modules/x.
		"modules/caller/modules.tf": `
module "neighbour" {
  source = "../neighbour"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "./x" must be in a directory named modules`,
		Range:    ruletest.Range("modules.tf", 9, 3, 17),
	}, {
		Rule:     childModuleDir,
		Severity: tflint.ERROR,
		Message:  `child module "./modules/a/b" must be in a directory named modules`,
		Range:    ruletest.Range("modules.tf", 12, 3, 27),
	}}, got)
}

func TestChildModuleDir_UsesConfiguredParentDirAndSeverity(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(`
  parent_dir = "./terraform/lib/"
  severity   = "warning"`),
		"modules.tf": `
module "ok" {
  source = "./terraform/lib/x"
}
module "default" {
  source = "./modules/x"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     childModuleDir,
		Severity: tflint.WARNING,
		Message:  `child module "./modules/x" must be in ./terraform/lib/<name>`,
		Range:    ruletest.Range("modules.tf", 6, 3, 25),
	}}, got)
}

func TestChildModuleDir_RejectsInvalidParentDir(t *testing.T) {
	for _, parentDir := range []string{"", ".", "/abs/modules", "../modules", "a/../../b"} {
		t.Run(parentDir, func(t *testing.T) {
			_, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
				".tflint.hcl": childModuleDirConfig(`parent_dir = "` + parentDir + `"`),
				"modules.tf":  `module "x" { source = "./modules/x" }`,
			})
			if err == nil || !strings.Contains(err.Error(), `"parent_dir"`) {
				t.Fatalf("want a parent_dir error, got %v", err)
			}
		})
	}
}

func TestChildModuleDir_IgnoresRemoteSources(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewChildModuleDirRule(), map[string]string{
		".tflint.hcl": childModuleDirConfig(""),
		"modules.tf": `
module "registry" {
  source  = "Azure/naming/azurerm"
  version = "0.4.0"
}
module "git" {
  source = "git::https://example.com/vpc.git//modules/x?ref=v1.2.0"
}
module "github" {
  source = "github.com/hashicorp/example"
}
module "s3" {
  source = "s3::https://s3-eu-west-1.amazonaws.com/bucket/vpc.zip"
}
module "absolute" {
  source = "/opt/modules/x"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, nil, got)
}
