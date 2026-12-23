package e2e

import (
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

// The fixture's .tflint.hcl is the example configuration of the README (and of #1),
// minus `source`/`version`, which a local build doesn't use. Its tree follows that
// convention: a root module with a generated backend.tf, Manifests named after their
// API group and kind (one of them by override), data sources in a file of any name
// (the example leaves them unchecked), and a Child module in modules/<name> that
// follows the same convention. All four rules are enabled, and none reports anything.
func TestExampleConfigLintsAConformingTreeCleanly(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/example_config")
	modules := []string{"root", "root/modules/network"}

	t.Run("plain run in each module", func(t *testing.T) {
		var got []e2etest.Issue
		for _, m := range modules {
			got = append(got, e2etest.Run(t, repo, m)...)
		}
		e2etest.AssertIssues(t, nil, got)
	})
	t.Run("--chdir to each module", func(t *testing.T) {
		var got []e2etest.Issue
		for _, m := range modules {
			got = append(got, e2etest.Run(t, repo, "", "--chdir="+m)...)
		}
		e2etest.AssertIssues(t, nil, got)
	})
	t.Run("--recursive from the repo root", func(t *testing.T) {
		e2etest.AssertIssues(t, nil, e2etest.Run(t, repo, "", "--recursive"))
	})
}
