package rules_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

const manifestFile = "pigeonhole_manifest_file"

func manifestFileConfig(body string) string {
	return "rule \"pigeonhole_manifest_file\" {\n  enabled = true\n" + body + "\n}\n"
}

func runManifestFile(t *testing.T, files map[string]string) []ruletest.Issue {
	t.Helper()
	got, err := ruletest.Run(t, rules.NewManifestFileRule(), files)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// literalManifest is a kubernetes_manifest block named name, with its header on line 1.
func literalManifest(name, apiVersion, kind string) string {
	return fmt.Sprintf(`resource "kubernetes_manifest" %q {
  manifest = {
    apiVersion = %q
    kind       = %q
    metadata   = { name = "x" }
  }
}
`, name, apiVersion, kind)
}

// manifestIssue is the issue for a kubernetes_manifest block whose header is on line 1 of file.
func manifestIssue(file, name string, sev tflint.Severity, msg string) ruletest.Issue {
	header := fmt.Sprintf(`resource "kubernetes_manifest" %q`, name)
	return ruletest.Issue{
		Rule:     manifestFile,
		Severity: sev,
		Message:  msg,
		Range:    ruletest.Range(file, 1, 1, len(header)+1),
	}
}

func misplacedManifest(file, name, target string) ruletest.Issue {
	return manifestIssue(file, name, tflint.ERROR, fmt.Sprintf(`kubernetes_manifest %q must be in %s`, name, target))
}

func TestManifestFile_ReportsLiteralManifestInTheWrongFile(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf":     literalManifest("cert", "cert-manager.io/v1", "Certificate"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		misplacedManifest("main.tf", "cert", "cert_manager_certificate.tf"),
	}, got)
}

// The corpus from #1.
var manifestCorpus = []struct{ apiVersion, kind, file string }{
	{"cert-manager.io/v1", "Certificate", "cert_manager_certificate.tf"},
	{"cert-manager.io/v1", "ClusterIssuer", "cert_manager_cluster_issuer.tf"},
	{"gateway.networking.k8s.io/v1", "Gateway", "k8s_networking_gateway_gateway.tf"},
	{"gateway.networking.k8s.io/v1", "GRPCRoute", "k8s_networking_gateway_grpc_route.tf"},
	{"gateway.networking.k8s.io/v1", "HTTPRoute", "k8s_networking_gateway_http_route.tf"},
	{"gateway.networking.k8s.io/v1", "ReferenceGrant", "k8s_networking_gateway_reference_grant.tf"},
	{"apiextensions.k8s.io/v1", "CustomResourceDefinition", "k8s_apiextensions_custom_resource_definition.tf"},
	{"kro.run/v1alpha1", "ResourceGraphDefinition", "kro_resource_graph_definition.tf"},
	{"monitoring.coreos.com/v1", "PodMonitor", "coreos_monitoring_pod_monitor.tf"},
	{"monitoring.coreos.com/v1", "PrometheusRule", "coreos_monitoring_prometheus_rule.tf"},
	{"postgresql.cnpg.io/v1", "DatabaseRole", "cnpg_postgresql_database_role.tf"},
	{"snapshot.storage.k8s.io/v1", "VolumeSnapshotClass", "k8s_storage_snapshot_volume_snapshot_class.tf"},
	{"traefik.io/v1alpha1", "Middleware", "traefik_middleware.tf"},
}

func TestManifestFile_DefaultFormatPassesTheCorpusExactly(t *testing.T) {
	if len(manifestCorpus) != 13 {
		t.Fatalf("corpus has %d entries, want 13", len(manifestCorpus))
	}
	for _, c := range manifestCorpus {
		t.Run(c.apiVersion+" "+c.kind, func(t *testing.T) {
			src := literalManifest("m", c.apiVersion, c.kind)
			ok := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), c.file: src})
			ruletest.AssertIssues(t, nil, ok)
			bad := runManifestFile(t, map[string]string{".tflint.hcl": manifestFileConfig(""), "main.tf": src})
			ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "m", c.file)}, bad)
		})
	}
}

// One unknown element makes TFLint's whole value unknown; the literal map still names
// apiVersion and kind.
func TestManifestFile_FallsBackToTheLiteralMapWhenTheValueIsUnknown(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf": `resource "kubernetes_manifest" "cert" {
  manifest = {
    apiVersion = "cert-manager.io/v1"
    kind       = "Certificate"
    metadata   = { name = var.unset }
  }
}
variable "unset" {}
`,
	})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "cert", "cert_manager_certificate.tf")}, got)
}

func TestManifestFile_ReadsAManifestBuiltViaLocals(t *testing.T) {
	for name, locals := range map[string]string{
		"known": `locals {
  group = "cert-manager.io"
  cert  = { apiVersion = "${local.group}/v1", kind = "Certificate", metadata = { name = "x" } }
}`,
		"with an unknown element": `locals {
  cert = { apiVersion = "cert-manager.io/v1", kind = "Certificate", metadata = { name = var.unset } }
}
variable "unset" {}`,
	} {
		t.Run(name, func(t *testing.T) {
			got := runManifestFile(t, map[string]string{
				".tflint.hcl": manifestFileConfig(""),
				"main.tf":     "resource \"kubernetes_manifest\" \"cert\" {\n  manifest = local.cert\n}\n",
				"locals.tf":   locals,
			})
			ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "cert", "cert_manager_certificate.tf")}, got)
		})
	}
}

const unknownManifest = `resource "kubernetes_manifest" "crd" {
  manifest = {
    apiVersion = var.api_version
    kind       = "CustomResourceDefinition"
  }
}
variable "api_version" {}
`

func unresolvedManifest(sev tflint.Severity) ruletest.Issue {
	return manifestIssue("main.tf", "crd", sev,
		`kubernetes_manifest "crd": cannot determine apiVersion/kind; add an override for "kubernetes_manifest.crd"`)
}

func TestManifestFile_ReportsAnUnknownManifestAsUnresolved(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf":     unknownManifest,
	})
	ruletest.AssertIssues(t, []ruletest.Issue{unresolvedManifest(tflint.WARNING)}, got)
}

func TestManifestFile_UnresolvedHasItsOwnSeverity(t *testing.T) {
	for level, want := range map[string][]ruletest.Issue{
		"error":   {unresolvedManifest(tflint.ERROR)},
		"warning": {unresolvedManifest(tflint.WARNING)},
		"notice":  {unresolvedManifest(tflint.NOTICE)},
		"ignore":  nil,
	} {
		t.Run(level, func(t *testing.T) {
			got := runManifestFile(t, map[string]string{
				".tflint.hcl": manifestFileConfig(fmt.Sprintf("unresolved = %q\nseverity = \"notice\"", level)),
				"main.tf":     unknownManifest,
			})
			ruletest.AssertIssues(t, want, got)
		})
	}
}

func TestManifestFile_OverrideNamesTheFileOfAnUnknownManifest(t *testing.T) {
	config := manifestFileConfig(`overrides = { "kubernetes_manifest.crd" = "crds.tf" }`)
	ok := runManifestFile(t, map[string]string{".tflint.hcl": config, "crds.tf": unknownManifest})
	ruletest.AssertIssues(t, nil, ok)

	bad := runManifestFile(t, map[string]string{".tflint.hcl": config, "main.tf": unknownManifest})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "crd", "crds.tf")}, bad)
}

func TestManifestFile_HonoursTheSeverityOption(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(`severity = "warning"`),
		"main.tf":     literalManifest("cert", "cert-manager.io/v1", "Certificate"),
	})
	want := misplacedManifest("main.tf", "cert", "cert_manager_certificate.tf")
	want.Severity = tflint.WARNING
	ruletest.AssertIssues(t, []ruletest.Issue{want}, got)
}

func TestManifestFile_IsAnOptInRuleOfTheRuleSet(t *testing.T) {
	rs := rules.NewRuleSet("0.0.0")
	if !slices.Contains(rs.RuleNames(), manifestFile) {
		t.Fatalf("rules %v do not include %s", rs.RuleNames(), manifestFile)
	}
	applyConfig(t, rs, &tflint.Config{Rules: map[string]*tflint.RuleConfig{}})
	for _, r := range rs.EnabledRules {
		if r.Name() == manifestFile {
			t.Errorf("%s is enabled without a rule block", manifestFile)
		}
	}
}

func TestManifestFile_IgnoresOtherResources(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf":     "resource \"kubernetes_config_map_v1\" \"x\" {}\n",
	})
	ruletest.AssertIssues(t, nil, got)
}

func TestManifestFile_RejectsInvalidConfig(t *testing.T) {
	for name, body := range map[string]string{
		"severity":     `severity = "fatal"`,
		"unresolved":   `unresolved = "fatal"`,
		"format":       `format = "{{ .Nope"`,
		"override key": `overrides = { "kubernetes_manifest" = "x.tf" }`,
		"override":     `overrides = { "kubernetes_manifest.x" = "[" }`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ruletest.Run(t, rules.NewManifestFileRule(), map[string]string{
				".tflint.hcl": manifestFileConfig(body),
				"main.tf":     literalManifest("x", "v1", "ConfigMap"),
			})
			if err == nil || !strings.Contains(err.Error(), manifestFile) {
				t.Errorf("err = %v, want a %s config error", err, manifestFile)
			}
		})
	}
}

// ADR-0002: while pigeonhole_manifest_file is enabled it owns the Manifest types.
func TestManifestFile_OwnsManifestTypesInResourceFileOnlyWhileEnabled(t *testing.T) {
	files := map[string]string{
		".tflint.hcl": resourceFileConfig(""),
		"main.tf": resourceBlock("kubernetes_manifest", "a") +
			resourceBlock("kubectl_manifest", "b") +
			resourceBlock("time_sleep", "c"),
	}
	header := func(typ, name string) string { return fmt.Sprintf(`resource %q %q`, typ, name) }
	issue := func(line int, typ, name, target string) ruletest.Issue {
		return ruletest.Issue{
			Rule: resourceFile, Severity: tflint.ERROR,
			Message: fmt.Sprintf("%s must be in %s", header(typ, name), target),
			Range:   ruletest.Range("main.tf", line, 1, len(header(typ, name))+1),
		}
	}
	sleep := issue(3, "time_sleep", "c", "time_sleeps.tf")

	for name, c := range map[string]struct {
		enabled []string
		want    []ruletest.Issue
	}{
		"resource_file alone": {
			enabled: []string{resourceFile},
			want: []ruletest.Issue{
				issue(1, "kubernetes_manifest", "a", "kubernetes_manifests.tf"),
				issue(2, "kubectl_manifest", "b", "kubectl_manifests.tf"),
				sleep,
			},
		},
		"with manifest_file": {enabled: []string{resourceFile, manifestFile}, want: []ruletest.Issue{sleep}},
	} {
		t.Run(name, func(t *testing.T) {
			rs := rules.NewRuleSet("0.0.0")
			config := &tflint.Config{Rules: map[string]*tflint.RuleConfig{}}
			for _, r := range c.enabled {
				config.Rules[r] = &tflint.RuleConfig{Name: r, Enabled: true}
			}
			applyConfig(t, rs, config)
			got, err := ruletest.Run(t, ruleNamed(t, rs, resourceFile), files)
			if err != nil {
				t.Fatal(err)
			}
			ruletest.AssertIssues(t, c.want, got)
		})
	}
}

func ruleNamed(t *testing.T, rs *rules.RuleSet, name string) tflint.Rule {
	t.Helper()
	for _, r := range rs.Rules {
		if r.Name() == name {
			return r
		}
	}
	t.Fatalf("no rule %s", name)
	return nil
}

func TestManifestFile_CoreGroupIsCoreByDefault(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(""),
		"main.tf":     literalManifest("cm", "v1", "ConfigMap"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "cm", "core_config_map.tf")}, got)
}

func TestManifestFile_UsesTheConfiguredCoreGroup(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(`core_group = "k8s"`),
		"main.tf":     literalManifest("cm", "v1", "ConfigMap"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "cm", "k8s_config_map.tf")}, got)
}

func TestManifestFile_UsesACustomFormat(t *testing.T) {
	got := runManifestFile(t, map[string]string{
		".tflint.hcl": manifestFileConfig(`format = "{{ .Group }}-{{ .Version }}-{{ .Kind | lower }}.tf"`),
		"main.tf":     literalManifest("cert", "cert-manager.io/v1", "Certificate"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{misplacedManifest("main.tf", "cert", "cert-manager.io-v1-certificate.tf")}, got)
}
