package rules

import (
	"fmt"
	"regexp"
	"strings"
	"text/template"

	"github.com/gertd/go-pluralize"
)

// fileTemplate is a configured filename format: a Go text/template rendered per block.
type fileTemplate struct {
	tmpl *template.Template
}

// fileTemplateData is what a filename format can use. Rules add fields here as they
// need them (e.g. .Provider for data sources).
type fileTemplateData struct {
	Type string
	Name string
	// Provider is the provider name: the type prefix before the first _, or the whole
	// type if there is none (azurerm_client_config → azurerm, http → http).
	Provider string
}

// providerName returns the provider name of a resource or data source type. Aliases and
// the provider meta-argument are ignored (ADR-0001).
func providerName(typ string) string {
	provider, _, _ := strings.Cut(typ, "_")
	return provider
}

// pluralizer builds regex tables on creation, so it is shared.
var pluralizer = pluralize.NewClient()

var templateFuncs = template.FuncMap{
	// plural pluralizes the whole string, which in practice means its last word:
	// kubernetes_ingress → kubernetes_ingresses; already-plural words stay as they are.
	"plural": pluralizer.Plural,
	// trimSuffixRegex removes the match of pattern at the end of s (anchor it with $).
	"trimSuffixRegex": func(pattern, s string) (string, error) {
		re, err := regexp.Compile("(?:" + pattern + ")$")
		if err != nil {
			return "", err
		}
		return re.ReplaceAllString(s, ""), nil
	},
	"snake": snake,
	"lower": strings.ToLower,
}

func parseFileTemplate(format string) (*fileTemplate, error) {
	tmpl, err := template.New("format").Option("missingkey=error").Funcs(templateFuncs).Parse(format)
	if err != nil {
		return nil, err
	}
	return &fileTemplate{tmpl: tmpl}, nil
}

// render returns the filename for data (fileTemplateData, or a rule's own struct such
// as manifestTemplateData). It must be a plain file name, without glob characters, so
// it can be used as a pattern that matches only itself.
func (t *fileTemplate) render(data any) (string, error) {
	var sb strings.Builder
	if err := t.tmpl.Execute(&sb, data); err != nil {
		return "", err
	}
	name := sb.String()
	if name == "" || strings.ContainsAny(name, `/\*?[`) {
		return "", fmt.Errorf("format rendered %q, which is not a file name", name)
	}
	return name, nil
}

// snake snake-cases s: word boundaries at case changes (keeping acronyms together, so
// HTTPRoute → http_route), and every run of non-alphanumerics (e.g. -) becomes _.
// A string that is already lowercase alphanumeric is returned unchanged (k8s stays k8s).
func snake(s string) string {
	var out []rune
	rs := []rune(s)
	sep := func() {
		if len(out) > 0 && out[len(out)-1] != '_' {
			out = append(out, '_')
		}
	}
	for i, c := range rs {
		switch {
		case isUpper(c):
			prevLowerOrDigit := i > 0 && (isLower(rs[i-1]) || isDigit(rs[i-1]))
			acronymEnd := i > 0 && isUpper(rs[i-1]) && i+1 < len(rs) && isLower(rs[i+1])
			if prevLowerOrDigit || acronymEnd {
				sep()
			}
			out = append(out, c-'A'+'a')
		case isLower(c) || isDigit(c):
			out = append(out, c)
		default:
			sep()
		}
	}
	return strings.TrimSuffix(string(out), "_")
}

func isUpper(c rune) bool { return c >= 'A' && c <= 'Z' }
func isLower(c rune) bool { return c >= 'a' && c <= 'z' }
func isDigit(c rune) bool { return c >= '0' && c <= '9' }
