package e2e

import (
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

// The fixture is a root → app module tree with pigeonhole_resource_file enabled too,
// which leaves the Manifests alone. In place: a literal Certificate whose metadata is
// unknown (literal fallback), a ConfigMap built in a local with an unknown element
// (core group), unknown CRDs named by overrides, a kubectl heredoc, a yamlencode(...)
// with an unknown namespace (literal fallback), two documents that agree, and two that
// disagree named by an override. Reported: a misplaced HTTPRoute, Middleware and
// GRPCRoute, a Manifest whose apiVersion is unknown, a dynamic yaml_body, and
// documents that disagree.
func TestManifestFileIsTheSameHoweverTflintIsInvoked(t *testing.T) {
	repo := e2etest.Repo(t, "testdata/e2e/manifest_file")
	issue := func(severity, file string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: "pigeonhole_manifest_file", Severity: severity, Message: msg, File: file, Line: line, Column: 1}
	}
	want := []e2etest.Issue{
		issue("error", "root/main.tf", 5, `kubernetes_manifest "misplaced" must be in k8s_networking_gateway_http_route.tf`),
		issue("warning", "root/main.tf", 14, `kubernetes_manifest "unknown": cannot determine apiVersion/kind; add an override for "kubernetes_manifest.unknown"`),
		issue("warning", "root/main.tf", 22, `kubectl_manifest "mixed": its documents belong in different files (cert_manager_certificate.tf, cert_manager_cluster_issuer.tf); add an override for "kubectl_manifest.mixed"`),
		issue("warning", "root/main.tf", 33, `kubectl_manifest "dynamic": cannot determine apiVersion/kind; add an override for "kubectl_manifest.dynamic"`),
		issue("error", "root/modules/app/main.tf", 1, `kubernetes_manifest "strip_prefix" must be in traefik_middleware.tf`),
		issue("error", "root/modules/app/main.tf", 9, `kubectl_manifest "route" must be in k8s_networking_gateway_grpc_route.tf`),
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
