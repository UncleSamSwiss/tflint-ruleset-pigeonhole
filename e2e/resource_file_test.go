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

	t.Run("plain run in each module", func(t *testing.T) {
		var got []e2etest.Issue
		for _, m := range modules {
			got = append(got, e2etest.Run(t, repo, m)...)
		}
		e2etest.AssertIssues(t, want, got)
	})
	t.Run("--chdir to each module", func(t *testing.T) {
		var got []e2etest.Issue
		for _, m := range modules {
			got = append(got, e2etest.Run(t, repo, "", "--chdir="+m)...)
		}
		e2etest.AssertIssues(t, want, got)
	})
	t.Run("--recursive from the repo root", func(t *testing.T) {
		e2etest.AssertIssues(t, want, e2etest.Run(t, repo, "", "--recursive"))
	})
}
