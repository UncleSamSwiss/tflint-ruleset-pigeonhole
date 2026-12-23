package rules

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// ChildModuleDirRuleName is the name of the rule that puts each Child module in a
// dedicated directory of its Calling module.
const ChildModuleDirRuleName = "pigeonhole_child_module_dir"

// childModuleDirConfig is the HCL shape of `rule "pigeonhole_child_module_dir" { ... }`.
type childModuleDirConfig struct {
	ParentDir        *string `hclext:"parent_dir,optional"`
	RequireOwnParent *bool   `hclext:"require_own_parent,optional"`
	Severity         string  `hclext:"severity,optional"`
}

type childModuleDirSettings struct {
	parentDir string // clean, slash-separated, relative
	// requireOwnParent (strict) requires parentDir to belong to the Calling module.
	// Otherwise (loose) the directory directly above the Child module only has to be
	// named parentDir.
	requireOwnParent bool
	severity         tflint.Severity
}

func parseChildModuleDirConfig(raw childModuleDirConfig) (*childModuleDirSettings, error) {
	s := &childModuleDirSettings{parentDir: "modules", requireOwnParent: true}
	if raw.ParentDir != nil {
		dir := path.Clean(*raw.ParentDir)
		if *raw.ParentDir == "" || dir == "." || path.IsAbs(dir) || dir == ".." || strings.HasPrefix(dir, "../") {
			return nil, fmt.Errorf(`"parent_dir": %q must be a relative directory inside the calling module, like "modules"`, *raw.ParentDir)
		}
		s.parentDir = dir
	}
	if raw.RequireOwnParent != nil {
		s.requireOwnParent = *raw.RequireOwnParent
	}
	var err error
	if s.severity, err = parseSeverity(raw.Severity); err != nil {
		return nil, err
	}
	return s, nil
}

// ChildModuleDirRule is pigeonhole_child_module_dir: each Child module must live in
// <calling module dir>/<parent_dir>/<name>.
type ChildModuleDirRule struct {
	baseRule
}

// NewChildModuleDirRule returns pigeonhole_child_module_dir.
func NewChildModuleDirRule() *ChildModuleDirRule {
	return &ChildModuleDirRule{baseRule{name: ChildModuleDirRuleName}}
}

// Check reports every Child module that is not in <parent_dir>/<name>, at its source
// attribute. Remote sources are ignored.
func (r *ChildModuleDirRule) Check(runner tflint.Runner) error {
	var raw childModuleDirConfig
	if err := runner.DecodeRuleConfig(r.Name(), &raw); err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}
	settings, err := parseChildModuleDirConfig(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Name(), err)
	}

	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{{
			Type:       "module",
			LabelNames: []string{"name"},
			Body:       &hclext.BodySchema{Attributes: []hclext.AttributeSchema{{Name: "source"}}},
		}},
	}, &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone})
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		attr, ok := block.Body.Attributes["source"]
		if !ok {
			continue
		}
		source, ok := literalString(attr.Expr)
		if !ok || !isChildModuleSource(source) {
			continue
		}
		var msg string
		if settings.requireOwnParent {
			if settings.allowsOwn(source) {
				continue
			}
			msg = fmt.Sprintf("child module %q must be in ./%s/<name>", source, settings.parentDir)
		} else {
			callerDir, err := callingModuleDir(runner, block.DefRange.Filename)
			if err != nil {
				return err
			}
			if settings.allowsAny(callerDir, source) {
				continue
			}
			msg = fmt.Sprintf("child module %q must be in a directory named %s", source, settings.parentDir)
		}
		if err := runner.EmitIssue(withSeverity(r, settings.severity), msg, attr.Range); err != nil {
			return err
		}
	}
	return nil
}

// allowsOwn reports whether a Child module source, relative to its Calling module, is
// <parent_dir>/<name> (strict mode).
func (s *childModuleDirSettings) allowsOwn(source string) bool {
	rest, ok := strings.CutPrefix(path.Clean(source), s.parentDir+"/")
	return ok && rest != "" && !strings.Contains(rest, "/")
}

// allowsAny reports whether the directory directly above the Child module that
// source points to, from the absolute callerDir, is parent_dir (loose mode).
func (s *childModuleDirSettings) allowsAny(callerDir, source string) bool {
	target := filepath.ToSlash(filepath.Join(callerDir, filepath.FromSlash(source)))
	return strings.HasSuffix(path.Dir(target), "/"+s.parentDir)
}

// callingModuleDir returns the absolute directory of the Calling module, given the
// file name of its module block. The file name is relative to tflint's start
// directory, GetOriginalwd(), for plain runs, --chdir and --recursive alike.
func callingModuleDir(runner tflint.Runner, filename string) (string, error) {
	if filepath.IsAbs(filename) {
		return filepath.Dir(filename), nil
	}
	wd, err := runner.GetOriginalwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, filepath.Dir(filename)), nil
}

// isChildModuleSource reports whether source is local (see Child module in GLOSSARY.md).
func isChildModuleSource(source string) bool {
	return strings.HasPrefix(source, "./") || strings.HasPrefix(source, "../")
}

// literalString returns the value of a static string expression. Terraform requires
// module sources to be literals.
func literalString(expr hcl.Expression) (string, bool) {
	v, diags := expr.Value(nil)
	if diags.HasErrors() || !v.IsKnown() || v.IsNull() || v.Type() != cty.String {
		return "", false
	}
	return v.AsString(), true
}
