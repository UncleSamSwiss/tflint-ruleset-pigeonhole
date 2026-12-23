package e2e

import (
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

// The fixture is a root → app module tree. Each module has one resource in a wrong
// file, and the app module also a data source in a wrong file; the others are in their
// default file, an overridden file, or excluded. The rule's severity is "warning".
func TestResourceFileIsTheSameHoweverTflintIsInvoked(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/resource_file")
	issue := func(file string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: "pigeonhole_resource_file", Severity: "warning", Message: msg, File: file, Line: line, Column: 1}
	}
	want := []e2etest.Issue{
		issue("root/main.tf", 5, `resource "time_sleep" "misplaced" must be in time_sleeps.tf`),
		issue("root/modules/app/main.tf", 1, `resource "random_password" "db" must be in random_passwords.tf`),
		issue("root/modules/app/main.tf", 3, `data "azurerm_client_config" "current" must be in data_azurerm.tf`),
	}
	modules := []string{"root", "root/modules/app"}
	e2etest.AssertEveryInvocation(t, repo, modules, want)
}
