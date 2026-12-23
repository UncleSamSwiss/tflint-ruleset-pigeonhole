package rules_test

import (
	"fmt"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/ruletest"
	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/rules"
)

const resourceFile = "pigeonhole_resource_file"

func resourceFileConfig(body string) string {
	return "rule \"pigeonhole_resource_file\" {\n  enabled = true\n" + body + "\n}\n"
}

func runResourceFile(t *testing.T, files map[string]string) []ruletest.Issue {
	t.Helper()
	got, err := ruletest.Run(t, rules.NewResourceFileRule(), files)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// resourceIssue is the issue for a resource block written as `resource "<typ>" "<name>" {}`
// on line 1 of file.
func resourceIssue(file, typ, name, target string) ruletest.Issue {
	header := fmt.Sprintf(`resource %q %q`, typ, name)
	return ruletest.Issue{
		Rule:     resourceFile,
		Severity: tflint.ERROR,
		Message:  fmt.Sprintf("%s must be in %s", header, target),
		Range:    ruletest.Range(file, 1, 1, len(header)+1),
	}
}

func resourceBlock(typ, name string) string { return fmt.Sprintf("resource %q %q {}\n", typ, name) }

// The corpus from #1: a real codebase that passes the original in-house checker.
var resourceCorpus = []struct{ typ, file string }{
	{"azurerm_dns_a_record", "azurerm_dns_a_records.tf"},
	{"azurerm_dns_zone", "azurerm_dns_zones.tf"},
	{"azurerm_federated_identity_credential", "azurerm_federated_identity_credentials.tf"},
	{"azurerm_key_vault", "azurerm_key_vaults.tf"},
	{"azurerm_kubernetes_cluster", "azurerm_kubernetes_clusters.tf"},
	{"azurerm_private_dns_zone_virtual_network_link", "azurerm_private_dns_zone_virtual_network_links.tf"},
	{"azurerm_private_endpoint", "azurerm_private_endpoints.tf"},
	{"azurerm_resource_group", "azurerm_resource_groups.tf"},
	{"azurerm_role_assignment", "azurerm_role_assignments.tf"},
	{"azurerm_storage_account_network_rules", "azurerm_storage_account_network_rules.tf"},
	{"azurerm_storage_container_immutability_policy", "azurerm_storage_container_immutability_policies.tf"},
	{"azurerm_storage_management_policy", "azurerm_storage_management_policies.tf"},
	{"azurerm_user_assigned_identity", "azurerm_user_assigned_identities.tf"},
	{"azuread_application", "azuread_applications.tf"},
	{"helm_release", "helm_releases.tf"},
	{"kubernetes_annotations", "kubernetes_annotations.tf"},
	{"kubernetes_labels", "kubernetes_labels.tf"},
	{"kubernetes_cluster_role_binding_v1", "kubernetes_cluster_role_bindings.tf"},
	{"kubernetes_config_map_v1", "kubernetes_config_maps.tf"},
	{"kubernetes_cron_job_v1", "kubernetes_cron_jobs.tf"},
	{"kubernetes_deployment_v1", "kubernetes_deployments.tf"},
	{"kubernetes_ingress_class_v1", "kubernetes_ingress_classes.tf"},
	{"kubernetes_ingress_v1", "kubernetes_ingresses.tf"},
	{"kubernetes_namespace_v1", "kubernetes_namespaces.tf"},
	{"kubernetes_persistent_volume_claim_v1", "kubernetes_persistent_volume_claims.tf"},
	{"kubernetes_secret_v1", "kubernetes_secrets.tf"},
	{"kubernetes_service_account_v1", "kubernetes_service_accounts.tf"},
	{"kubernetes_stateful_set_v1", "kubernetes_stateful_sets.tf"},
	{"null_resource", "null_resources.tf"},
	{"random_password", "random_passwords.tf"},
	{"time_rotating", "time_rotatings.tf"},
	{"time_sleep", "time_sleeps.tf"},
	{"time_static", "time_statics.tf"},
	{"tls_private_key", "tls_private_keys.tf"},
}

func TestResourceFile_DefaultFormatPassesTheCorpusExactly(t *testing.T) {
	if len(resourceCorpus) != 34 {
		t.Fatalf("corpus has %d entries, want 34", len(resourceCorpus))
	}
	for _, tc := range resourceCorpus {
		t.Run(tc.typ, func(t *testing.T) {
			got := runResourceFile(t, map[string]string{
				".tflint.hcl": resourceFileConfig(""),
				tc.file:       resourceBlock(tc.typ, "ok"),
				"main.tf":     resourceBlock(tc.typ, "misplaced"),
			})
			ruletest.AssertIssues(t, []ruletest.Issue{resourceIssue("main.tf", tc.typ, "misplaced", tc.file)}, got)
		})
	}
}

func TestResourceFile_OverridesByTypeAndByTypeName(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`overrides = {
  "helm_release"         = "helm.tf"
  "helm_release.traefik" = "ingress.tf"
  "null_resource"        = "null_*.tf"
}`),
		"helm.tf":          resourceBlock("helm_release", "app"),
		"ingress.tf":       resourceBlock("helm_release", "traefik"),
		"null_things.tf":   resourceBlock("null_resource", "glob"),
		"helm_releases.tf": resourceBlock("helm_release", "default_file"),
		"main.tf":          resourceBlock("helm_release", "traefik"),
		"other.tf":         resourceBlock("time_sleep", "wait"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		resourceIssue("helm_releases.tf", "helm_release", "default_file", "helm.tf"),
		resourceIssue("main.tf", "helm_release", "traefik", "ingress.tf"),
		resourceIssue("other.tf", "time_sleep", "wait", "time_sleeps.tf"),
	}, got)
}

func TestResourceFile_ExcludesByTypeAndByTypeName(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`
exclude   = ["null_resource", "helm_release.legacy"]
overrides = { "null_resource" = "nulls.tf" }`),
		"main.tf": resourceBlock("null_resource", "a") + resourceBlock("helm_release", "legacy") +
			resourceBlock("helm_release", "app"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     resourceFile,
		Severity: tflint.ERROR,
		Message:  `resource "helm_release" "app" must be in helm_releases.tf`,
		Range:    ruletest.Range("main.tf", 3, 1, 30),
	}}, got)
}

func TestResourceFile_HonoursTheSeverityOption(t *testing.T) {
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
			got := runResourceFile(t, map[string]string{
				".tflint.hcl": resourceFileConfig(tc.option),
				"main.tf":     resourceBlock("time_sleep", "wait"),
			})
			want := resourceIssue("main.tf", "time_sleep", "wait", "time_sleeps.tf")
			want.Severity = tc.want
			ruletest.AssertIssues(t, []ruletest.Issue{want}, got)
		})
	}
}

func TestResourceFile_ChecksCountZeroAndForEachBlocksOnce(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(""),
		"main.tf": `resource "time_sleep" "zero" {
  count = 0
}
resource "time_sleep" "each" {
  for_each = toset(["a", "b"])
}
`,
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		resourceIssue("main.tf", "time_sleep", "zero", "time_sleeps.tf"),
		{
			Rule:     resourceFile,
			Severity: tflint.ERROR,
			Message:  `resource "time_sleep" "each" must be in time_sleeps.tf`,
			Range:    ruletest.Range("main.tf", 4, 1, 29),
		},
	}, got)
}

func TestResourceFile_RejectsInvalidConfig(t *testing.T) {
	for name, body := range map[string]string{
		"unknown severity":           `severity = "fatal"`,
		"unknown option":             `formats = "x.tf"`,
		"malformed template":         `format = "{{ .Type"`,
		"unknown template field":     `format = "{{ .Kind }}.tf"`,
		"unknown function":           `format = "{{ .Type | upper }}.tf"`,
		"invalid regex":              `format = "{{ .Type | trimSuffixRegex \"[\" }}.tf"`,
		"format renders a path":      `format = "dir/{{ .Type }}.tf"`,
		"format renders nothing":     `format = "{{ if false }}x{{ end }}"`,
		"three-part key":             `overrides = { "a.b.c" = "x.tf" }`,
		"empty key part":             `exclude = ["a."]`,
		"malformed override glob":    `overrides = { "a" = "[x.tf" }`,
		"override with directory":    `overrides = { "a" = "dir/x.tf" }`,
		"unknown block kind":         `blocks = ["resource", "module"]`,
		"malformed data_format":      `data_format = "{{ .Provider"`,
		"data_format renders a path": `data_format = "data/{{ .Provider }}.tf"`,
		"bare data key":              `exclude = ["data"]`,
		"four-part data key":         `exclude = ["data.a.b.c"]`,
		"empty data key part":        `overrides = { "data..b" = "x.tf" }`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ruletest.Run(t, rules.NewResourceFileRule(), map[string]string{
				".tflint.hcl": resourceFileConfig(body),
				"main.tf":     resourceBlock("time_sleep", "wait") + dataBlock("http", "x"),
			})
			if err == nil {
				t.Fatal("want a config error, got none")
			}
		})
	}
}

func TestResourceFile_UsesACustomFormat(t *testing.T) {
	for _, tc := range []struct {
		name, format, typ, label, want string
	}{
		{"<type>.tf", `{{ .Type }}.tf`, "kubernetes_ingress_v1", "web", "kubernetes_ingress_v1.tf"},
		{"<type>_<name>.tf", `{{ .Type }}_{{ .Name }}.tf`, "helm_release", "traefik", "helm_release_traefik.tf"},
		{"snake", `{{ .Name | snake }}.tf`, "null_resource", "HTTPRoute-cert-managerK8s", "http_route_cert_manager_k8s.tf"},
		{"snake keeps lowercase alphanumerics", `{{ .Name | snake }}.tf`, "null_resource", "k8s", "k8s.tf"},
		{"lower", `{{ .Name | lower }}.tf`, "null_resource", "MyName", "myname.tf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runResourceFile(t, map[string]string{
				".tflint.hcl": resourceFileConfig(fmt.Sprintf("format = %q", tc.format)),
				tc.want:       resourceBlock(tc.typ, tc.label),
				"main.tf":     resourceBlock(tc.typ, tc.label),
			})
			ruletest.AssertIssues(t, []ruletest.Issue{resourceIssue("main.tf", tc.typ, tc.label, tc.want)}, got)
		})
	}
}

// dataIssue is the issue for a data block written as `data "<typ>" "<name>" {}` on
// line 1 of file.
func dataIssue(file, typ, name, target string) ruletest.Issue {
	header := fmt.Sprintf(`data %q %q`, typ, name)
	return ruletest.Issue{
		Rule:     resourceFile,
		Severity: tflint.ERROR,
		Message:  fmt.Sprintf("%s must be in %s", header, target),
		Range:    ruletest.Range(file, 1, 1, len(header)+1),
	}
}

func dataBlock(typ, name string) string { return fmt.Sprintf("data %q %q {}\n", typ, name) }

func TestResourceFile_PutsDataSourcesInOneFilePerProvider(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl":     resourceFileConfig(""),
		"data_azurerm.tf": dataBlock("azurerm_client_config", "current") + dataBlock("azurerm_subscription", "this"),
		"data_http.tf":    dataBlock("http", "ok"),
		"main.tf":         dataBlock("azurerm_client_config", "misplaced"),
		"other.tf":        dataBlock("http", "misplaced"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		dataIssue("main.tf", "azurerm_client_config", "misplaced", "data_azurerm.tf"),
		dataIssue("other.tf", "http", "misplaced", "data_http.tf"),
	}, got)
}

func TestResourceFile_IgnoresTheProviderMetaArgumentOfDataSources(t *testing.T) {
	block := "data \"azurerm_client_config\" \"secondary\" {\n  provider = azurerm.secondary\n}\n"
	got := runResourceFile(t, map[string]string{
		".tflint.hcl":     resourceFileConfig(""),
		"data_azurerm.tf": block,
		"main.tf":         block,
	})
	ruletest.AssertIssues(t, []ruletest.Issue{dataIssue("main.tf", "azurerm_client_config", "secondary", "data_azurerm.tf")}, got)
}

func TestResourceFile_LeavesDataSourcesUncheckedWithBlocksResource(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`blocks = ["resource"]`),
		"main.tf":     dataBlock("azurerm_client_config", "current") + resourceBlock("time_sleep", "wait"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{{
		Rule:     resourceFile,
		Severity: tflint.ERROR,
		Message:  `resource "time_sleep" "wait" must be in time_sleeps.tf`,
		Range:    ruletest.Range("main.tf", 2, 1, 29),
	}}, got)
}

func TestResourceFile_UsesACustomDataFormat(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl":                resourceFileConfig(`data_format = "data_{{ .Type | plural }}.tf"`),
		"data_azurerm_subnets.tf":    dataBlock("azurerm_subnet", "ok"),
		"data_azurerm.tf":            dataBlock("azurerm_subnet", "misplaced"),
		"azurerm_resource_groups.tf": resourceBlock("azurerm_resource_group", "rg"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{dataIssue("data_azurerm.tf", "azurerm_subnet", "misplaced", "data_azurerm_subnets.tf")}, got)
}

func TestResourceFile_OffersProviderInFormat(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`format = "{{ .Provider }}.tf"`),
		"azurerm.tf":  resourceBlock("azurerm_resource_group", "ok"),
		"main.tf":     resourceBlock("random_password", "db"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{resourceIssue("main.tf", "random_password", "db", "random.tf")}, got)
}

func TestResourceFile_DataKeysInOverridesAffectOnlyDataSources(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`overrides = {
  "data.http"          = "http.tf"
  "data.http.special"  = "special.tf"
  "data.time_static.x" = "lookups.tf"
}`),
		"http.tf":    dataBlock("http", "plain"),
		"special.tf": dataBlock("http", "special"),
		"lookups.tf": dataBlock("time_static", "x"),
		// A resource with the same type and name keeps its default file.
		"main.tf":  resourceBlock("time_static", "x"),
		"other.tf": dataBlock("http", "special"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		resourceIssue("main.tf", "time_static", "x", "time_statics.tf"),
		dataIssue("other.tf", "http", "special", "special.tf"),
	}, got)
}

func TestResourceFile_DataKeysInExcludeAffectOnlyDataSources(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`exclude = ["data.http", "data.time_static.x"]`),
		"main.tf":     dataBlock("http", "a") + dataBlock("time_static", "x") + resourceBlock("http", "a"),
		"other.tf":    resourceBlock("time_static", "x"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{
		{
			Rule:     resourceFile,
			Severity: tflint.ERROR,
			Message:  `resource "http" "a" must be in https.tf`,
			Range:    ruletest.Range("main.tf", 3, 1, 20),
		},
		resourceIssue("other.tf", "time_static", "x", "time_statics.tf"),
	}, got)
}

func TestResourceFile_ChecksOnlyDataSourcesWithBlocksData(t *testing.T) {
	got := runResourceFile(t, map[string]string{
		".tflint.hcl": resourceFileConfig(`blocks = ["data"]`),
		"main.tf":     dataBlock("http", "x") + resourceBlock("time_sleep", "wait"),
	})
	ruletest.AssertIssues(t, []ruletest.Issue{dataIssue("main.tf", "http", "x", "data_http.tf")}, got)
}
