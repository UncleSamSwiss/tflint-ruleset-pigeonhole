package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// ResourceFileRuleName is the name of the rule that puts each resource in the file
// named after its type.
const ResourceFileRuleName = "pigeonhole_resource_file"

// defaultResourceFormat strips a trailing _vN and pluralizes:
// kubernetes_ingress_v1 → kubernetes_ingresses.tf.
const defaultResourceFormat = `{{ .Type | trimSuffixRegex "_v[0-9]+$" | plural }}.tf`

// defaultDataFormat puts all of a provider's data sources in one file:
// data "azurerm_client_config" → data_azurerm.tf (ADR-0001).
const defaultDataFormat = `data_{{ .Provider }}.tf`

// resourceFileConfig is the HCL shape of `rule "pigeonhole_resource_file" { ... }`.
// Decoding is strict, so other rules that read this config (ADR-0002) use this type.
type resourceFileConfig struct {
	Blocks     []string          `hclext:"blocks,optional"`
	Format     string            `hclext:"format,optional"`
	DataFormat string            `hclext:"data_format,optional"`
	Overrides  map[string]string `hclext:"overrides,optional"`
	Exclude    []string          `hclext:"exclude,optional"`
	Severity   string            `hclext:"severity,optional"`
}

// defaultResourceFileBlocks is the default of `blocks`: the block kinds checked.
var defaultResourceFileBlocks = []string{"resource", "data"}

// checkedBlocks returns the block kinds the rule checks: `blocks`, or its default.
func (c resourceFileConfig) checkedBlocks() []string {
	if len(c.Blocks) == 0 {
		return defaultResourceFileBlocks
	}
	return c.Blocks
}

// formatOptions maps each block kind `blocks` accepts to the option holding its format.
var formatOptions = map[string]struct {
	name     string
	value    func(resourceFileConfig) string
	fallback string
}{
	"resource": {"format", func(c resourceFileConfig) string { return c.Format }, defaultResourceFormat},
	"data":     {"data_format", func(c resourceFileConfig) string { return c.DataFormat }, defaultDataFormat},
}

type resourceFileSettings struct {
	// formats maps each checked block kind ("resource", "data") to its filename format.
	formats   map[string]*fileTemplate
	overrides map[blockKey]Patterns
	exclude   map[blockKey]bool
	severity  tflint.Severity
}

// blockKey is a parsed key of `overrides` and `exclude`, which use Terraform address
// style: "type" or "type.name" for a resource, "data.type" or "data.type.name" for a
// data source. name is "" for a type key.
type blockKey struct {
	kind, typ, name string
}

func parseBlockKey(key string) (blockKey, error) {
	parts := strings.Split(key, ".")
	kind := "resource"
	if parts[0] == "data" {
		kind, parts = "data", parts[1:]
	}
	if len(parts) == 0 || len(parts) > 2 || slices.Contains(parts, "") {
		return blockKey{}, fmt.Errorf(`key %q: must be "type", "type.name", "data.type" or "data.type.name"`, key)
	}
	k := blockKey{kind: kind, typ: parts[0]}
	if len(parts) == 2 {
		k.name = parts[1]
	}
	return k, nil
}

func parseResourceFileConfig(raw resourceFileConfig) (*resourceFileSettings, error) {
	s := &resourceFileSettings{
		formats:   map[string]*fileTemplate{},
		overrides: map[blockKey]Patterns{},
		exclude:   map[blockKey]bool{},
	}
	var err error
	if s.severity, err = parseSeverity(raw.Severity); err != nil {
		return nil, err
	}
	for _, kind := range raw.checkedBlocks() {
		option, ok := formatOptions[kind]
		if !ok {
			return nil, fmt.Errorf(`"blocks": unknown block type %q, must be "resource" or "data"`, kind)
		}
		format := option.value(raw)
		if format == "" {
			format = option.fallback
		}
		if s.formats[kind], err = parseFileTemplate(format); err != nil {
			return nil, fmt.Errorf("%q: %w", option.name, err)
		}
	}
	for key, file := range raw.Overrides {
		k, err := parseBlockKey(key)
		if err != nil {
			return nil, fmt.Errorf(`"overrides": %w`, err)
		}
		if s.overrides[k], err = parsePatterns([]string{file}); err != nil {
			return nil, fmt.Errorf(`"overrides": %s: %w`, key, err)
		}
	}
	for _, key := range raw.Exclude {
		k, err := parseBlockKey(key)
		if err != nil {
			return nil, fmt.Errorf(`"exclude": %w`, err)
		}
		s.exclude[k] = true
	}
	return s, nil
}

// allowedFiles returns where a block of the given kind ("resource"), type and name
// may be, or ok = false if it is excluded. "type.name" keys win over "type" keys.
func (s *resourceFileSettings) allowedFiles(kind, typ, name string) (_ Patterns, ok bool, _ error) {
	keys := []blockKey{{kind, typ, name}, {kind, typ, ""}}
	for _, k := range keys {
		if s.exclude[k] {
			return nil, false, nil
		}
	}
	for _, k := range keys {
		if p, found := s.overrides[k]; found {
			return p, true, nil
		}
	}
	file, err := s.formats[kind].render(fileTemplateData{Type: typ, Name: name, Provider: providerName(typ)})
	if err != nil {
		return nil, false, err
	}
	return Patterns{file}, true, nil
}

// ResourceFileRule is pigeonhole_resource_file: each resource must sit in the file its
// format (or an override) names.
type ResourceFileRule struct {
	baseRule
}

// NewResourceFileRule returns pigeonhole_resource_file.
func NewResourceFileRule() *ResourceFileRule {
	return &ResourceFileRule{baseRule{name: ResourceFileRuleName}}
}

// Check reports every resource outside its target file.
func (r *ResourceFileRule) Check(runner tflint.Runner) error {
	var raw resourceFileConfig
	if err := runner.DecodeRuleConfig(r.Name(), &raw); err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}
	settings, err := parseResourceFileConfig(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}

	schema := &hclext.BodySchema{}
	for _, kind := range sortedKeys(settings.formats) {
		schema.Blocks = append(schema.Blocks, hclext.BlockSchema{Type: kind, LabelNames: blockLabels[kind]})
	}
	// ExpandModeNone: count = 0 blocks are checked too, and count/for_each blocks once.
	content, err := runner.GetModuleContent(schema, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		typ, name := block.Labels[0], block.Labels[1]
		if block.Type == "resource" && isManifestType(typ) && r.ruleEnabled(ManifestFileRuleName) {
			continue // owned by pigeonhole_manifest_file (ADR-0002)
		}
		allowed, ok, err := settings.allowedFiles(block.Type, typ, name)
		if err != nil {
			return fmt.Errorf("%s: %s %q %q: %w", r.Name(), block.Type, typ, name, err)
		}
		if !ok || allowed.Match(block.DefRange.Filename) {
			continue
		}
		msg := fmt.Sprintf("%s %q %q must be in %s", block.Type, typ, name, allowed)
		if err := runner.EmitIssue(withSeverity(r, settings.severity), msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}
