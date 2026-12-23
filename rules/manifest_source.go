package rules

import (
	"errors"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// manifestID is what names a Manifest's file: its apiVersion and kind.
type manifestID struct {
	APIVersion, Kind string
}

// manifestSource reads the Manifests of one resource type from its attribute.
// read returns one manifestID per document (a kubectl_manifest yaml_body may hold
// several), or none if they can't be determined; the rule then reports the block as
// unresolved.
type manifestSource struct {
	attribute string
	read      func(runner tflint.Runner, expr hcl.Expression) ([]manifestID, error)
}

// manifestSources maps each Manifest resource type to its source. While
// pigeonhole_manifest_file is enabled, pigeonhole_resource_file skips these types.
var manifestSources = map[string]manifestSource{
	"kubernetes_manifest": {attribute: "manifest", read: readKubernetesManifest},
	"kubectl_manifest":    {attribute: "yaml_body", read: readKubectlManifest},
}

// isManifestType reports whether resources of type typ are owned by
// pigeonhole_manifest_file while it is enabled (ADR-0002), whether or not it can read
// them yet.
func isManifestType(typ string) bool {
	return typ == "kubernetes_manifest" || typ == "kubectl_manifest"
}

// readKubernetesManifest reads `manifest = { apiVersion = ..., kind = ... }`.
func readKubernetesManifest(runner tflint.Runner, expr hcl.Expression) ([]manifestID, error) {
	apiVersion, err := stringAt(runner, expr, "apiVersion")
	if err != nil || apiVersion == "" {
		return nil, err
	}
	kind, err := stringAt(runner, expr, "kind")
	if err != nil || kind == "" {
		return nil, err
	}
	return []manifestID{{APIVersion: apiVersion, Kind: kind}}, nil
}

// stringAt returns the string at key of the map or object expr evaluates to, or ""
// if it can't be determined.
//
// The evaluated value is used first. TFLint makes a whole map unknown when any part of
// it is (e.g. `metadata = { name = var.x }`), so the literal fallback then looks at the
// expression instead: in a literal `{ ... }` map the key's value is evaluated on its
// own, and `local.NAME` is followed to the local's expression.
func stringAt(runner tflint.Runner, expr hcl.Expression, key string) (string, error) {
	return stringAtVisiting(runner, expr, key, map[string]bool{})
}

func stringAtVisiting(runner tflint.Runner, expr hcl.Expression, key string, visiting map[string]bool) (string, error) {
	v, err := evaluate(runner, expr)
	if err != nil {
		return "", err
	}
	if s := index(v, key); s.IsKnown() {
		return knownString(s), nil
	}
	if pairs, diags := hcl.ExprMap(expr); !diags.HasErrors() {
		for _, p := range pairs {
			k, diags := p.Key.Value(nil)
			if diags.HasErrors() || knownString(k) != key {
				continue
			}
			s, err := evaluate(runner, p.Value)
			return knownString(s), err
		}
		return "", nil
	}
	if t, diags := hcl.AbsTraversalForExpr(expr); !diags.HasErrors() && t.RootName() == "local" && len(t) == 2 {
		attr, ok := t[1].(hcl.TraverseAttr)
		if !ok || visiting[attr.Name] {
			return "", nil
		}
		visiting[attr.Name] = true
		local, err := findLocal(runner, attr.Name)
		if err != nil || local == nil {
			return "", err
		}
		return stringAtVisiting(runner, local, key, visiting)
	}
	return "", nil
}

// findLocal returns the expression of local name in the module's files, or nil.
func findLocal(runner tflint.Runner, name string) (hcl.Expression, error) {
	files, err := runner.GetFiles()
	if err != nil {
		return nil, err
	}
	schema := &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{{Type: "locals"}}}
	for _, f := range files {
		content, _, diags := f.Body.PartialContent(schema)
		if diags.HasErrors() {
			continue
		}
		for _, b := range content.Blocks {
			attrs, diags := b.Body.JustAttributes()
			if diags.HasErrors() {
				continue
			}
			if a, ok := attrs[name]; ok {
				return a.Expr, nil
			}
		}
	}
	return nil, nil
}

// evaluate evaluates expr like TFLint, returning an unknown value where TFLint can't
// know it without a plan.
func evaluate(runner tflint.Runner, expr hcl.Expression) (cty.Value, error) {
	var v cty.Value
	err := runner.EvaluateExpr(expr, &v, nil)
	switch {
	case err == nil:
		return v, nil
	case errors.Is(err, tflint.ErrUnknownValue), errors.Is(err, tflint.ErrUnevaluable),
		errors.Is(err, tflint.ErrSensitive), errors.Is(err, tflint.ErrNullValue):
		return cty.DynamicVal, nil
	default:
		return cty.NilVal, err
	}
}

// index returns v[key] for a known map or object v, otherwise an unknown value.
func index(v cty.Value, key string) cty.Value {
	if !v.IsKnown() || v.IsNull() {
		return cty.DynamicVal
	}
	t := v.Type()
	switch {
	case t.IsObjectType() && t.HasAttribute(key):
		return v.GetAttr(key)
	case t.IsMapType() && v.HasIndex(cty.StringVal(key)).True():
		return v.Index(cty.StringVal(key))
	}
	return cty.DynamicVal
}

// knownString returns v as a string, or "" if it is unknown, null or not a string.
func knownString(v cty.Value) string {
	if !v.IsKnown() || v.IsNull() || !v.Type().Equals(cty.String) {
		return ""
	}
	return v.AsString()
}
