package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// ManifestFileRuleName is the name of the rule that puts each Manifest resource in the
// file named after its API group and kind.
const ManifestFileRuleName = "pigeonhole_manifest_file"

// defaultManifestFormat: cert-manager.io/v1 Certificate → cert_manager_certificate.tf.
const defaultManifestFormat = `{{ .GroupReversedSnake }}_{{ .KindSnake }}.tf`

// manifestFileConfig is the HCL shape of `rule "pigeonhole_manifest_file" { ... }`.
type manifestFileConfig struct {
	Format     string            `hclext:"format,optional"`
	Overrides  map[string]string `hclext:"overrides,optional"`
	CoreGroup  string            `hclext:"core_group,optional"`
	Unresolved string            `hclext:"unresolved,optional"`
	Severity   string            `hclext:"severity,optional"`
}

type manifestFileSettings struct {
	format    *fileTemplate
	overrides map[string]Patterns // "type.name" → allowed files
	coreGroup string
	// unresolved is the severity of "cannot determine" issues; nil means ignore them.
	unresolved *tflint.Severity
	severity   tflint.Severity
}

func parseManifestFileConfig(raw manifestFileConfig) (*manifestFileSettings, error) {
	s := &manifestFileSettings{overrides: map[string]Patterns{}, coreGroup: raw.CoreGroup}
	var err error
	if s.severity, err = parseSeverity(raw.Severity); err != nil {
		return nil, err
	}
	switch raw.Unresolved {
	case "ignore":
	case "":
		sev := tflint.WARNING
		s.unresolved = &sev
	default:
		sev, err := parseSeverity(raw.Unresolved)
		if err != nil {
			return nil, fmt.Errorf(`"unresolved": must be "error", "warning", "notice" or "ignore", got %q`, raw.Unresolved)
		}
		s.unresolved = &sev
	}
	if s.coreGroup == "" {
		s.coreGroup = "core"
	}
	format := raw.Format
	if format == "" {
		format = defaultManifestFormat
	}
	if s.format, err = parseFileTemplate(format); err != nil {
		return nil, fmt.Errorf(`"format": %w`, err)
	}
	for key, file := range raw.Overrides {
		parts := strings.Split(key, ".")
		if len(parts) != 2 || slices.Contains(parts, "") {
			return nil, fmt.Errorf(`"overrides": key %q: must be "type.name"`, key)
		}
		if s.overrides[key], err = parsePatterns([]string{file}); err != nil {
			return nil, fmt.Errorf(`"overrides": %s: %w`, key, err)
		}
	}
	return s, nil
}

// manifestTemplateData is what the manifest `format` can use.
type manifestTemplateData struct {
	APIVersion string // cert-manager.io/v1
	Group      string // cert-manager.io; "" for the core group
	Version    string // v1
	Kind       string // ClusterIssuer
	// GroupReversedSnake is Group without its top-level domain, labels reversed and
	// snake-cased, joined with _ (gateway.networking.k8s.io → k8s_networking_gateway).
	// For the core group it is `core_group`.
	GroupReversedSnake string
	KindSnake          string // cluster_issuer
}

// fileFor renders the filename for one Manifest.
func (s *manifestFileSettings) fileFor(m manifestID) (string, error) {
	group, version, found := strings.Cut(m.APIVersion, "/")
	if !found {
		group, version = "", m.APIVersion
	}
	return s.format.render(manifestTemplateData{
		APIVersion:         m.APIVersion,
		Group:              group,
		Version:            version,
		Kind:               m.Kind,
		GroupReversedSnake: groupReversedSnake(group, s.coreGroup),
		KindSnake:          snake(m.Kind),
	})
}

func groupReversedSnake(group, coreGroup string) string {
	if group == "" {
		return coreGroup
	}
	labels := strings.Split(group, ".")
	if len(labels) > 1 {
		labels = labels[:len(labels)-1] // drop the top-level domain
	}
	slices.Reverse(labels)
	for i, l := range labels {
		labels[i] = snake(l)
	}
	return strings.Join(labels, "_")
}

// ManifestFileRule is pigeonhole_manifest_file: each Manifest resource must sit in the
// file its format (or an override) names.
type ManifestFileRule struct {
	baseRule
}

// NewManifestFileRule returns pigeonhole_manifest_file.
func NewManifestFileRule() *ManifestFileRule {
	return &ManifestFileRule{baseRule{name: ManifestFileRuleName}}
}

// Check reports every Manifest resource outside its target file, and every one whose
// target file can't be determined.
func (r *ManifestFileRule) Check(runner tflint.Runner) error {
	var raw manifestFileConfig
	if err := runner.DecodeRuleConfig(r.Name(), &raw); err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}
	settings, err := parseManifestFileConfig(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}

	body := &hclext.BodySchema{}
	for _, typ := range sortedKeys(manifestSources) {
		body.Attributes = append(body.Attributes, hclext.AttributeSchema{Name: manifestSources[typ].attribute})
	}
	schema := &hclext.BodySchema{Blocks: []hclext.BlockSchema{{Type: "resource", LabelNames: blockLabels["resource"], Body: body}}}
	content, err := runner.GetModuleContent(schema, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		typ, name := block.Labels[0], block.Labels[1]
		source, ok := manifestSources[typ]
		if !ok {
			continue
		}
		address := typ + "." + name
		allowed, ok := settings.overrides[address]
		if !ok {
			var problem string
			if allowed, problem, err = settings.allowedFiles(runner, source, block); err != nil {
				return fmt.Errorf("%s: %s: %w", r.Name(), address, err)
			}
			if problem != "" {
				if settings.unresolved == nil {
					continue
				}
				msg := fmt.Sprintf("%s %q: %s; add an override for %q", typ, name, problem, address)
				if err := runner.EmitIssue(withSeverity(r, *settings.unresolved), msg, block.DefRange); err != nil {
					return err
				}
				continue
			}
		}
		if allowed.Match(block.DefRange.Filename) {
			continue
		}
		msg := fmt.Sprintf("%s %q must be in %s", typ, name, allowed)
		if err := runner.EmitIssue(withSeverity(r, settings.severity), msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// allowedFiles returns the target file of block, or why it can't be determined.
// A block with several Manifests (multi-document YAML) is unresolved unless they all
// name the same file.
func (s *manifestFileSettings) allowedFiles(runner tflint.Runner, source manifestSource, block *hclext.Block) (Patterns, string, error) {
	var manifests []manifestID
	if attr, ok := block.Body.Attributes[source.attribute]; ok {
		var err error
		if manifests, err = source.read(runner, attr.Expr); err != nil {
			return nil, "", err
		}
	}
	if len(manifests) == 0 {
		return nil, "cannot determine apiVersion/kind", nil
	}
	var files []string
	for _, m := range manifests {
		file, err := s.fileFor(m)
		if err != nil {
			return nil, "", err
		}
		if !slices.Contains(files, file) {
			files = append(files, file)
		}
	}
	if len(files) > 1 {
		return nil, fmt.Sprintf("its documents belong in different files (%s)", strings.Join(files, ", ")), nil
	}
	return Patterns(files), "", nil
}
