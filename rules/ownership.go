package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// ownership is what the other enabled rules of a RuleSet own, so a rule skips those
// blocks (ADR-0002).
type ownership struct {
	// manifests: pigeonhole_manifest_file owns the Manifest resource types.
	manifests bool
	// kinds: pigeonhole_resource_file owns these block kinds (its `blocks`).
	kinds map[string]bool
}

// ownedElsewhere returns what the enabled rules other than r own. It is worked out at
// Check time because pigeonhole_resource_file's `blocks` can only be read through a
// runner, which ApplyConfig doesn't have.
func (r *baseRule) ownedElsewhere(runner tflint.Runner) (ownership, error) {
	o := ownership{kinds: map[string]bool{}}
	if r.name != ManifestFileRuleName && r.ruleEnabled(ManifestFileRuleName) {
		o.manifests = true
	}
	if r.name != ResourceFileRuleName && r.ruleEnabled(ResourceFileRuleName) {
		var owner resourceFileConfig
		if err := runner.DecodeRuleConfig(ResourceFileRuleName, &owner); err != nil {
			return ownership{}, fmt.Errorf("%s: %w", ResourceFileRuleName, err)
		}
		for _, kind := range owner.checkedBlocks() {
			o.kinds[kind] = true
		}
	}
	return o, nil
}

// ownsKind reports whether every block of kind is owned elsewhere.
func (o ownership) ownsKind(kind string) bool { return o.kinds[kind] }

// owns reports whether a block of kind ("resource") and type (its first label, or ""
// if it has none) is owned elsewhere.
func (o ownership) owns(kind, typ string) bool {
	return o.kinds[kind] || (o.manifests && kind == "resource" && isManifestType(typ))
}
