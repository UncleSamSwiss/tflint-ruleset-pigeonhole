# TFLint Ruleset: pigeonhole

A [TFLint](https://github.com/terraform-linters/tflint) plugin that enforces which file each Terraform block lives in: every block in its pigeonhole. Every rule is opt-in and configurable, so teams encode their own conventions.

Work in progress: see [#1](https://github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/issues/1).

## Rules

### `pigeonhole_block_file`

Each configured top-level block type (`terraform`, `provider`, `module`, `output`, `variable`, `locals`, `data`, `moved`, `import`, `removed`, `check`, `ephemeral`, `resource`) must be in one of its allowed files. Patterns match the file's basename, case-sensitively, with Go [`path.Match`](https://pkg.go.dev/path#Match) globs; exact names work too. A block type without a `files` entry isn't checked.

```hcl
rule "pigeonhole_block_file" {
  enabled  = true
  severity = "error" # default; or "warning", "notice"
  files = {
    terraform = ["main.tf", "backend.tf"]
    provider  = ["providers*.tf"]
    module    = ["modules.tf"]
    output    = ["outputs.tf"]
  }
}
```

### `pigeonhole_child_module_dir`

Each child module (a `module` block whose `source` starts with `./` or `../`) must be in `<calling module dir>/<parent_dir>/<name>`, exactly one level below `parent_dir`. `<name>` can be any directory name, so several `module` blocks can share one child module. Registry, git and other remote sources are ignored. Issues are reported at the `source` attribute.

```hcl
rule "pigeonhole_child_module_dir" {
  enabled            = true
  severity           = "error"   # default; or "warning", "notice"
  parent_dir         = "modules" # default
  require_own_parent = true      # default
}
```

With `require_own_parent = true` (strict), `parent_dir` must belong to the calling module: `./modules/x` passes, while `./x`, `./modules/a/b` and `../sibling/modules/x` are reported. With `false` (loose), the directory directly above the child module only has to be named `parent_dir`, so `../sibling/modules/x` passes, and so does `../x` from a module in `modules/`.

### `pigeonhole_resource_file`

Each `resource` block must be in the file named by `format`, a Go [`text/template`](https://pkg.go.dev/text/template) rendered with `.Type` and `.Name`. The default strips a trailing `_vN` from the type and pluralizes it, so `kubernetes_ingress_v1` goes in `kubernetes_ingresses.tf` (already-plural types such as `kubernetes_labels` stay as they are).

Template functions: `plural` (pluralizes the last word), `trimSuffixRegex "<regex>"` (removes a match at the end), `snake` (`HTTPRoute-x` → `http_route_x`) and `lower`.

`overrides` and `exclude` take Terraform-address keys: `type` or `type.name` (a `type.name` key wins over a `type` key). Override values are file names or globs, like `pigeonhole_block_file` patterns.

```hcl
rule "pigeonhole_resource_file" {
  enabled   = true
  severity  = "error" # default; or "warning", "notice"
  format    = "{{ .Type | trimSuffixRegex \"_v[0-9]+$\" | plural }}.tf" # default
  # format  = "{{ .Type }}.tf"            # one file per type
  # format  = "{{ .Type }}_{{ .Name }}.tf" # one file per resource
  overrides = { "helm_release.traefik" = "ingress.tf" }
  exclude   = ["null_resource"]
}
```

## Development

Go is pinned to 1.25.x by the `toolchain` line in `go.mod` (newer Go breaks the SDK's gRPC dependency); build with `CGO_ENABLED=0`.

```sh
make test   # unit tests, plus the end-to-end tests if tflint is on PATH
make e2e    # end-to-end tests only, failing if tflint is missing
make build
```

The end-to-end tests (`e2e/`) build the plugin and run the real `tflint` with a plain run, `--chdir` and `--recursive` over the fixture trees in `testdata/e2e/`.
