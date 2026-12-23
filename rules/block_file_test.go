package rules_test

import (
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

const blockFile = "pigeonhole_block_file"

func TestBlockFile_ReportsBlockInDisallowedFile(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
		".tflint.hcl": `
rule "pigeonhole_block_file" {
  enabled = true
  files   = { module = ["modules.tf"] }
}`,
		"main.tf": `
module "network" {
  source = "./modules/network"
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "module block must be in one of: modules.tf",
		Range:    ruletest.Range("main.tf", 2, 1, 17),
	}}, got)
}

func blockFileConfig(body string) string {
	return "rule \"pigeonhole_block_file\" {\n  enabled = true\n" + body + "\n}\n"
}

func TestBlockFile_AllowsBlockInAnyAllowedFile(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
		".tflint.hcl": blockFileConfig(`files = { terraform = ["main.tf", "backend.tf"] }`),
		"main.tf":     `terraform {}`,
		"backend.tf":  `terraform {}`,
		"other.tf":    `terraform {}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "terraform block must be in one of: main.tf, backend.tf",
		Range:    ruletest.Range("other.tf", 1, 1, 10),
	}}, got)
}

func TestBlockFile_MatchesGlobsAgainstTheBasenameCaseSensitively(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
		".tflint.hcl":             blockFileConfig(`files = { provider = ["providers*.tf"] }`),
		"providers.tf":            `provider "a" {}`,
		"providers.network.tf":    `provider "b" {}`,
		"modules/x/providers.tf":  `provider "c" {}`,
		"Providers.tf":            `provider "d" {}`,
		"main.tf":                 `provider "e" {}`,
		"providers/x/settings.tf": `provider "f" {}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	issue := func(file string) ruletest.Issue {
		return ruletest.Issue{
			Rule:     blockFile,
			Severity: tflint.ERROR,
			Message:  "provider block must be in one of: providers*.tf",
			Range:    ruletest.Range(file, 1, 1, 13),
		}
	}
	ruletest.AssertIssues(t, []ruletest.Issue{issue("Providers.tf"), issue("main.tf"), issue("providers/x/settings.tf")}, got)
}

func TestBlockFile_IgnoresUnconfiguredBlockTypes(t *testing.T) {
	got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
		".tflint.hcl": blockFileConfig(`files = { output = ["outputs.tf"] }`),
		"main.tf": `
variable "v" {}
locals {
  l = 1
}
resource "null_resource" "r" {}
output "o" {
  value = 1
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     blockFile,
		Severity: tflint.ERROR,
		Message:  "output block must be in one of: outputs.tf",
		Range:    ruletest.Range("main.tf", 7, 1, 11),
	}}, got)
}

func TestBlockFile_ChecksEveryTopLevelBlockType(t *testing.T) {
	// Each block type is configured to live in elsewhere.tf, so each one is reported.
	src := `
terraform {}
provider "p" {}
module "m" {
  source = "./m"
}
output "o" {
  value = 1
}
variable "v" {}
locals {}
data "d" "d" {}
moved {
  from = a.b
  to   = a.c
}
import {
  to = a.b
  id = "x"
}
removed {
  from = a.b
}
check "c" {}
ephemeral "e" "e" {}
resource "r" "r" {}
resource "r" "zero" {
  count = 0
}
`
	types := []string{"terraform", "provider", "module", "output", "variable", "locals", "data", "moved", "import", "removed", "check", "ephemeral", "resource"}
	files := "files = {\n"
	for _, typ := range types {
		files += "  " + typ + " = [\"elsewhere.tf\"]\n"
	}
	got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
		".tflint.hcl": blockFileConfig(files + "}"),
		"main.tf":     src,
	})
	if err != nil {
		t.Fatal(err)
	}
	reported := map[string]int{}
	for _, i := range got {
		reported[i.Message]++
	}
	for _, typ := range types {
		want := 1
		if typ == "resource" {
			want = 2 // a count = 0 block is still in the wrong file
		}
		if n := reported[typ+" block must be in one of: elsewhere.tf"]; n != want {
			t.Errorf("%s: %d issues, want %d (got %v)", typ, n, want, got)
		}
	}
}

func TestBlockFile_HonoursTheSeverityOption(t *testing.T) {
	for _, tc := range []struct {
		option string
		want   tflint.Severity
	}{
		{``, tflint.ERROR},
		{`severity = "error"`, tflint.ERROR},
		{`severity = "warning"`, tflint.WARNING},
		{`severity = "notice"`, tflint.NOTICE},
	} {
		t.Run(tc.option, func(t *testing.T) {
			got, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
				".tflint.hcl": blockFileConfig(tc.option + "\nfiles = { locals = [\"locals.tf\"] }"),
				"main.tf":     `locals {}`,
			})
			if err != nil {
				t.Fatal(err)
			}
			ruletest.AssertIssues(t, []ruletest.Issue{{
				Rule:     blockFile,
				Severity: tc.want,
				Message:  "locals block must be in one of: locals.tf",
				Range:    ruletest.Range("main.tf", 1, 1, 7),
			}}, got)
		})
	}
}

func TestBlockFile_RejectsInvalidConfig(t *testing.T) {
	for name, body := range map[string]string{
		"unknown severity":  `severity = "fatal"`,
		"unknown block":     `files = { resources = ["x.tf"] }`,
		"malformed glob":    `files = { module = ["[a.tf"] }`,
		"directory pattern": `files = { module = ["modules/*.tf"] }`,
		"empty file list":   `files = { module = [] }`,
		"unknown option":    `filez = {}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ruletest.Run(t, rules.NewBlockFileRule(), map[string]string{
				".tflint.hcl": blockFileConfig(body),
				"main.tf":     `module "m" {}`,
			})
			if err == nil {
				t.Fatal("want a config error, got none")
			}
		})
	}
}
