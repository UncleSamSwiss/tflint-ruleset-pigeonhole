package rules

import (
	"errors"
	"io"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"gopkg.in/yaml.v3"
)

// readKubectlManifest reads `yaml_body`: one manifestID per non-empty YAML document.
//
// The evaluated value is used first. When it is unknown and the expression is a
// literal `yamlencode(x)`, apiVersion and kind are read from x like a
// kubernetes_manifest's `manifest` (literal map, then local).
func readKubectlManifest(runner tflint.Runner, expr hcl.Expression) ([]manifestID, error) {
	v, err := evaluate(runner, expr)
	if err != nil {
		return nil, err
	}
	if body := knownString(v); body != "" {
		return manifestsInYAML(body), nil
	}
	if call, diags := hcl.ExprCall(expr); !diags.HasErrors() && call.Name == "yamlencode" && len(call.Arguments) == 1 {
		if fc, ok := expr.(*hclsyntax.FunctionCallExpr); !ok || !fc.ExpandFinal {
			return readKubernetesManifest(runner, call.Arguments[0])
		}
	}
	return nil, nil
}

// manifestsInYAML returns the apiVersion and kind of each non-empty document of body,
// or nil if body isn't valid YAML or a document lacks either.
func manifestsInYAML(body string) []manifestID {
	var manifests []manifestID
	dec := yaml.NewDecoder(strings.NewReader(body))
	for {
		var doc struct {
			APIVersion string `yaml:"apiVersion"`
			Kind       string `yaml:"kind"`
		}
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			return manifests
		}
		if err != nil {
			return nil
		}
		if len(node.Content) == 0 || node.Content[0].ShortTag() == "!!null" {
			continue // empty document, e.g. from a leading or trailing ---
		}
		if err := node.Decode(&doc); err != nil || doc.APIVersion == "" || doc.Kind == "" {
			return nil
		}
		manifests = append(manifests, manifestID{APIVersion: doc.APIVersion, Kind: doc.Kind})
	}
}
