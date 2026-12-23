package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/internal/e2etest"
)

// The fixture is a root module calling ./modules/network (twice, under different
// labels), ./flat and a registry module; network calls its sibling ../storage and its
// own ./subnet. Strict mode (the fixture's config) reports ./flat, ../storage and
// ./subnet; loose mode allows ../storage, whose parent directory is named modules.
func TestChildModuleDirIsTheSameHoweverTflintIsInvoked(t *testing.T) {
	issue := func(file string, line int, msg string) e2etest.Issue {
		return e2etest.Issue{Rule: "pigeonhole_child_module_dir", Severity: "error", Message: msg, File: file, Line: line, Column: 3}
	}
	modules := []string{"root", "root/flat", "root/modules/network", "root/modules/network/subnet", "root/modules/storage"}

	for _, mode := range []struct {
		name   string
		config string // replaces the rule block's body; "" keeps the fixture's config
		want   []e2etest.Issue
	}{{
		name: "strict",
		want: []e2etest.Issue{
			issue("root/modules.tf", 10, `child module "./flat" must be in ./modules/<name>`),
			issue("root/modules/network/modules.tf", 2, `child module "../storage" must be in ./modules/<name>`),
			issue("root/modules/network/modules.tf", 6, `child module "./subnet" must be in ./modules/<name>`),
		},
	}, {
		name:   "loose",
		config: "require_own_parent = false",
		want: []e2etest.Issue{
			issue("root/modules.tf", 10, `child module "./flat" must be in a directory named modules`),
			issue("root/modules/network/modules.tf", 6, `child module "./subnet" must be in a directory named modules`),
		},
	}} {
		t.Run(mode.name, func(t *testing.T) {
			repo := e2etest.Repo(t, "testdata/e2e/child_module_dir")
			if mode.config != "" {
				config := `plugin "terraform" { enabled = false }
plugin "pigeonhole" { enabled = true }
rule "pigeonhole_child_module_dir" {
  enabled = true
  ` + mode.config + `
}
`
				if err := os.WriteFile(filepath.Join(repo, ".tflint.hcl"), []byte(config), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want := mode.want

			t.Run("plain run in each module", func(t *testing.T) {
				var got []e2etest.Issue
				for _, m := range modules {
					got = append(got, e2etest.Run(t, repo, m)...)
				}
				e2etest.AssertIssues(t, want, got)
			})
			t.Run("--chdir to each module", func(t *testing.T) {
				var got []e2etest.Issue
				for _, m := range modules {
					got = append(got, e2etest.Run(t, repo, "", "--chdir="+m)...)
				}
				e2etest.AssertIssues(t, want, got)
			})
			t.Run("--recursive from the repo root", func(t *testing.T) {
				e2etest.AssertIssues(t, want, e2etest.Run(t, repo, "", "--recursive"))
			})
			t.Run("--chdir --recursive", func(t *testing.T) {
				e2etest.AssertIssues(t, want, e2etest.Run(t, repo, "", "--chdir=root", "--recursive"))
			})
			t.Run("--recursive from a nested directory", func(t *testing.T) {
				e2etest.AssertIssues(t, want[1:], e2etest.Run(t, repo, "root/modules", "--recursive"))
			})
		})
	}
}
