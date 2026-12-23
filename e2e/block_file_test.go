// Package e2e runs the real tflint binary with this plugin. See internal/e2etest.
package e2e

import (
	"os"
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

func TestMain(m *testing.M) { os.Exit(e2etest.Main(m)) }

// The fixture is a root → network → subnet module tree. Each module has one block in
// a wrong file; everything else is in an allowed file (exact names and globs) or of an
// unconfigured block type. The rule's severity is "warning".
func TestBlockFileIsTheSameHoweverTflintIsInvoked(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/block_file")
	issue := func(file string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: "pigeonhole_block_file", Severity: "warning", Message: msg, File: file, Line: line, Column: 1}
	}
	// Each module checked exactly once: no duplicates from parents checking children.
	want := []e2etest.Issue{
		issue("root/main.tf", 3, "output block must be in one of: outputs.tf"),
		issue("root/modules/network/main.tf", 1, "module block must be in one of: modules.tf"),
		issue("root/modules/network/subnet/main.tf", 1, "output block must be in one of: outputs.tf"),
	}
	modules := []string{"root", "root/modules/network", "root/modules/network/subnet"}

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
	t.Run("--chdir --recursive", func(t *testing.T) {
		e2etest.AssertIssues(t, want, e2etest.Run(t, repo, "", "--chdir=root", "--recursive"))
	})
	t.Run("--recursive from a nested directory", func(t *testing.T) {
		e2etest.AssertIssues(t, want[1:], e2etest.Run(t, repo, "root/modules", "--recursive"))
	})
}
