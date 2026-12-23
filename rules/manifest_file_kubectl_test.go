package rules_test

import (
	"fmt"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
)

// kubectlManifest is a kubectl_manifest block named name with yaml_body = body, with
// its header on line 1.
func kubectlManifest(name, body string) string {
	return fmt.Sprintf("resource \"kubectl_manifest\" %q {\n  yaml_body = %s\n}\n", name, body)
}

// heredoc wraps yaml, whose lines are indented by four spaces, in an indented heredoc.
func heredoc(yaml string) string { return "<<-YAML\n" + yaml + "  YAML" }

func yamlDoc(apiVersion, kind string) string {
	return fmt.Sprintf("    apiVersion: %s\n    kind: %s\n    metadata:\n      name: x\n", apiVersion, kind)
}

func kubectlIssue(file, name string, sev tflint.Severity, msg string) ruletest.Issue {
	header := fmt.Sprintf(`resource "kubectl_manifest" %q`, name)
	return ruletest.Issue{
		Rule:     manifestFile,
		Severity: sev,
		Message:  msg,
		Range:    ruletest.Range(file, 1, 1, len(header)+1),
	}
}

func misplacedKubectl(file, name, target string) ruletest.Issue {
	return kubectlIssue(file, name, tflint.ERROR, fmt.Sprintf(`kubectl_manifest %q must be in %s`, name, target))
}

func unresolvedKubectl(file, name, problem string) ruletest.Issue {
	return kubectlIssue(file, name, tflint.WARNING,
		fmt.Sprintf(`kubectl_manifest %q: %s; add an override for "kubectl_manifest.%s"`, name, problem, name))
}

func TestManifestFile_KubectlHeredocPassesTheCorpusExactly(t *testing.T) {
	for _, c := range manifestCorpus {
		t.Run(c.apiVersion+" "+c.kind, func(t *testing.T) {
			src := kubectlManifest("m", heredoc(yamlDoc(c.apiVersion, c.kind)))
			ok := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), c.file: src})
			ruletest.AssertIssues(t, nil, ok)
			bad := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), "main.tf": src})
			ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("main.tf", "m", c.file)}, bad)
		})
	}
}

func yamlencodeOf(apiVersion, kind, name string) string {
	return fmt.Sprintf("yamlencode({\n    apiVersion = %q\n    kind       = %q\n    metadata   = { name = %s }\n  })", apiVersion, kind, name)
}

func TestManifestFile_KubectlYamlencodePassesTheCorpusExactly(t *testing.T) {
	for _, c := range manifestCorpus {
		t.Run(c.apiVersion+" "+c.kind, func(t *testing.T) {
			src := kubectlManifest("m", yamlencodeOf(c.apiVersion, c.kind, `"x"`))
			ok := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), c.file: src})
			ruletest.AssertIssues(t, nil, ok)
			bad := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), "main.tf": src})
			ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("main.tf", "m", c.file)}, bad)
		})
	}
}

// One unknown field makes the whole yamlencode(...) unknown; its literal argument still
// names apiVersion and kind.
func TestManifestFile_KubectlFallsBackToTheLiteralYamlencodeArgument(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf":     kubectlManifest("cert", yamlencodeOf("cert-manager.io/v1", "Certificate", "var.unset")) + "variable \"unset\" {}\n",
	})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("main.tf", "cert", "cert_manager_certificate.tf")}, got)
}

// Dynamically built yaml_body values that are unknown without a plan.
var dynamicYAMLBodies = map[string]string{
	"variable":             "var.yaml",
	"interpolated heredoc": heredoc("    apiVersion: apiextensions.k8s.io/v1\n    kind: ${var.kind}\n"),
}

const dynamicVariables = "variable \"yaml\" {}\nvariable \"kind\" {}\n"

func TestManifestFile_ReportsADynamicYAMLBodyAsUnresolved(t *testing.T) {
	for name, body := range dynamicYAMLBodies {
		t.Run(name, func(t *testing.T) {
			got := runManifestFile(t, map[string]string{
				".tflint.hcl": manifestFileConfig(""),
				"main.tf":     kubectlManifest("crd", body) + dynamicVariables,
			})
			ruletest.AssertIssues(t, []ruletest.Issue{unresolvedKubectl("main.tf", "crd", "cannot determine apiVersion/kind")}, got)
		})
	}
}

func TestManifestFile_OverrideNamesTheFileOfADynamicYAMLBody(t *testing.T) {
	config := manifestFileConfig(`overrides = { "kubectl_manifest.crd" = "crds.tf" }`)
	for name, body := range dynamicYAMLBodies {
		t.Run(name, func(t *testing.T) {
			src := kubectlManifest("crd", body) + dynamicVariables
			ok := runManifestFile(t, map[string]string{".tflint.hcl": config, "crds.tf": src})
			ruletest.AssertIssues(t, nil, ok)
			bad := runManifestFile(t, map[string]string{".tflint.hcl": config, "main.tf": src})
			ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("main.tf", "crd", "crds.tf")}, bad)
		})
	}
}

// Empty documents (a leading or trailing ---) are ignored.
var agreeingDocuments = kubectlManifest("certs", heredoc("    ---\n"+
	yamlDoc("cert-manager.io/v1", "Certificate")+"    ---\n"+
	yamlDoc("cert-manager.io/v1", "Certificate")+"    ---\n"))

var disagreeingDocuments = kubectlManifest("certs", heredoc(
	yamlDoc("cert-manager.io/v1", "Certificate")+"    ---\n"+
		yamlDoc("cert-manager.io/v1", "ClusterIssuer")))

func TestManifestFile_MultiDocumentYAMLThatAgreesNamesItsFile(t *testing.T) {
	ok := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), "cert_manager_certificate.tf": agreeingDocuments})
	ruletest.AssertIssues(t, nil, ok)
	bad := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), "main.tf": agreeingDocuments})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("main.tf", "certs", "cert_manager_certificate.tf")}, bad)
}

func TestManifestFile_MultiDocumentYAMLThatDisagreesIsUnresolved(t *testing.T) {
	for _, file := range []string{"cert_manager_certificate.tf", "cert_manager_cluster_issuer.tf"} {
		got := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), file: disagreeingDocuments})
		ruletest.AssertIssues(t, []ruletest.Issue{unresolvedKubectl(file, "certs",
			"its documents belong in different files (cert_manager_certificate.tf, cert_manager_cluster_issuer.tf)")}, got)
	}
}

func TestManifestFile_OverrideNamesTheFileOfDisagreeingDocuments(t *testing.T) {
	config := manifestFileConfig(`overrides = { "kubectl_manifest.certs" = "cert_manager.tf" }`)
	ok := runManifestFile(t, map[string]string{".tflint.hcl": config, "cert_manager.tf": disagreeingDocuments})
	ruletest.AssertIssues(t, nil, ok)
	bad := runManifestFile(t, map[string]string{".tflint.hcl": config, "cert_manager_certificate.tf": disagreeingDocuments})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedKubectl("cert_manager_certificate.tf", "certs", "cert_manager.tf")}, bad)
}

func TestManifestFile_KubectlYAMLWithoutAPIVersionOrKindIsUnresolved(t *testing.T) {
	for name, yaml := range map[string]string{
		"invalid YAML":         "    apiVersion: [v1\n",
		"no kind":              "    apiVersion: v1\n",
		"one document no kind": yamlDoc("v1", "ConfigMap") + "    ---\n    apiVersion: v1\n",
		"only empty documents": "    ---\n    ---\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := runManifestFile(t, map[string]string{
				".tflint.hcl": manifestFileConfig(""),
				"main.tf":     kubectlManifest("m", heredoc(yaml)),
			})
			ruletest.AssertIssues(t, []ruletest.Issue{unresolvedKubectl("main.tf", "m", "cannot determine apiVersion/kind")}, got)
		})
	}
}
