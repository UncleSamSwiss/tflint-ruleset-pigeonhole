package e2e

import (
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

// Both rules are enabled, and pigeonhole_resource_file owns only data sources: each
// misplaced block is reported once, by its owning rule (ADR-0002).
func TestBlockFileLeavesResourceFileItsBlocks(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/block_file_ownership")
	issue := func(rule string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: rule, Severity: "error", Message: msg, File: "main.tf", Line: line, Column: 1}
	}
	e2etest.AssertIssues(t, []e2etest.Issue{
		issue("pigeonhole_resource_file", 1, `data "http" "misplaced" must be in data_http.tf`),
		issue("pigeonhole_block_file", 5, "resource block must be in one of: resources.tf"),
		issue("pigeonhole_block_file", 7, "output block must be in one of: outputs.tf"),
	}, e2etest.Run(t, repo, ""))
}

// pigeonhole_block_file lists resource, pigeonhole_manifest_file is enabled and
// pigeonhole_resource_file is not: the Manifests are reported once, by
// pigeonhole_manifest_file, and the other resource by pigeonhole_block_file (ADR-0002).
func TestBlockFileLeavesManifestFileItsManifests(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/block_file_manifests")
	issue := func(rule string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: rule, Severity: "error", Message: msg, File: "main.tf", Line: line, Column: 1}
	}
	e2etest.AssertIssues(t, []e2etest.Issue{
		issue("pigeonhole_manifest_file", 1, `kubernetes_manifest "issuer" must be in cert_manager_cluster_issuer.tf`),
		issue("pigeonhole_manifest_file", 8, `kubectl_manifest "cert" must be in cert_manager_certificate.tf`),
		issue("pigeonhole_block_file", 15, "resource block must be in one of: resources.tf"),
	}, e2etest.Run(t, repo, ""))
}
