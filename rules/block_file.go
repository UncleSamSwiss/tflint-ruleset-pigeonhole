package rules

import (
	"fmt"
	"sort"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// BlockFileRuleName is the name of the rule that puts each top-level block type in
// its configured files.
const BlockFileRuleName = "pigeonhole_block_file"

// blockLabels lists the top-level block types pigeonhole_block_file can check, with
// their label names.
var blockLabels = map[string][]string{
	"terraform": nil,
	"provider":  {"name"},
	"module":    {"name"},
	"output":    {"name"},
	"variable":  {"name"},
	"locals":    nil,
	"data":      {"type", "name"},
	"moved":     nil,
	"import":    nil,
	"removed":   nil,
	"check":     {"name"},
	"ephemeral": {"type", "name"},
	"resource":  {"type", "name"},
}

// blockFileConfig is the HCL shape of `rule "pigeonhole_block_file" { ... }`.
type blockFileConfig struct {
	Files    map[string][]string `hclext:"files,optional"`
	Severity string              `hclext:"severity,optional"`
}

type blockFileSettings struct {
	// files maps each checked block type to its allowed files. Block types without
	// an entry aren't checked.
	files    map[string]Patterns
	severity tflint.Severity
}

func parseBlockFileConfig(raw blockFileConfig) (*blockFileSettings, error) {
	s := &blockFileSettings{files: map[string]Patterns{}}
	var err error
	if s.severity, err = parseSeverity(raw.Severity); err != nil {
		return nil, err
	}
	for blockType, patterns := range raw.Files {
		if _, ok := blockLabels[blockType]; !ok {
			return nil, fmt.Errorf(`"files": unknown block type %q, must be one of: %s`, blockType, strings.Join(sortedKeys(blockLabels), ", "))
		}
		if len(patterns) == 0 {
			return nil, fmt.Errorf(`"files": %s: must list at least one file`, blockType)
		}
		if s.files[blockType], err = parsePatterns(patterns); err != nil {
			return nil, fmt.Errorf(`"files": %s: %w`, blockType, err)
		}
	}
	return s, nil
}

// BlockFileRule is pigeonhole_block_file: each configured top-level block type must
// sit in one of its allowed files.
type BlockFileRule struct {
	baseRule
}

// NewBlockFileRule returns pigeonhole_block_file.
func NewBlockFileRule() *BlockFileRule {
	return &BlockFileRule{baseRule{name: BlockFileRuleName}}
}

// Check reports every block of a configured type that is outside its allowed files.
func (r *BlockFileRule) Check(runner tflint.Runner) error {
	var raw blockFileConfig
	if err := runner.DecodeRuleConfig(r.Name(), &raw); err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}
	settings, err := parseBlockFileConfig(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}
	// While pigeonhole_resource_file is enabled, it owns the block kinds in its
	// `blocks` (ADR-0002).
	if r.ruleEnabled(ResourceFileRuleName) {
		var owner resourceFileConfig
		if err := runner.DecodeRuleConfig(ResourceFileRuleName, &owner); err != nil {
			return fmt.Errorf("%s: %w", ResourceFileRuleName, err)
		}
		for _, kind := range owner.checkedBlocks() {
			delete(settings.files, kind)
		}
	}
	if len(settings.files) == 0 {
		return nil
	}

	schema := &hclext.BodySchema{}
	for _, blockType := range sortedKeys(settings.files) {
		schema.Blocks = append(schema.Blocks, hclext.BlockSchema{Type: blockType, LabelNames: blockLabels[blockType]})
	}
	// ExpandModeNone: count = 0 blocks are checked too, and count/for_each blocks once.
	content, err := runner.GetModuleContent(schema, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		allowed := settings.files[block.Type]
		if allowed.Match(block.DefRange.Filename) {
			continue
		}
		msg := fmt.Sprintf("%s block must be in one of: %s", block.Type, allowed)
		if err := runner.EmitIssue(withSeverity(r, settings.severity), msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
