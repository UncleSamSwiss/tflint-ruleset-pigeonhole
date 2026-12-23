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

### `pigeonhole_manifest_file`

Each `kubernetes_manifest` must be in the file named after its Manifest's API group and kind. With the default `format`, the group is taken from `apiVersion`, its top-level domain is dropped, the remaining labels are reversed and snake-cased, and the snake-cased kind is appended:

| apiVersion | kind | File |
|---|---|---|
| `cert-manager.io/v1` | `ClusterIssuer` | `cert_manager_cluster_issuer.tf` |
| `gateway.networking.k8s.io/v1` | `HTTPRoute` | `k8s_networking_gateway_http_route.tf` |
| `monitoring.coreos.com/v1` | `PodMonitor` | `coreos_monitoring_pod_monitor.tf` |
| `v1` (core group) | `ConfigMap` | `core_config_map.tf` |

Snake-casing keeps acronyms together (`HTTPRoute` → `http_route`), turns `-` into `_`, and leaves already lowercase labels such as `k8s` as they are. A group with a single label (e.g. `apps`) is kept as it is. The core group (`apiVersion = "v1"`) has no domain, so `core_group` names it.

`format` is a Go [`text/template`](https://pkg.go.dev/text/template) with `.APIVersion`, `.Group` (empty for the core group), `.Version`, `.Kind`, `.GroupReversedSnake` and `.KindSnake`, plus the template functions of `pigeonhole_resource_file`.

`apiVersion` and `kind` are read from `manifest`, using the evaluated value first. Without a plan TFLint can't evaluate a map in which any value is unknown (e.g. `metadata = { namespace = var.namespace }`), so the rule then looks at the expression: in a literal `{ ... }` map, or in the `local.NAME` it refers to, `apiVersion` and `kind` are evaluated on their own. When they still can't be determined, the block is reported as unresolved ("cannot determine apiVersion/kind; add an override"), with the severity set by `unresolved` (default `warning`; `"ignore"` drops these reports) rather than by `severity`.

`overrides` take `type.name` keys and name the file (or glob) of that block. An override always wins over the derived file name.

While this rule is enabled, `pigeonhole_resource_file` leaves `kubernetes_manifest` and `kubectl_manifest` to it.

```hcl
rule "pigeonhole_manifest_file" {
  enabled    = true
  severity   = "error"   # default; or "warning", "notice"
  format     = "{{ .GroupReversedSnake }}_{{ .KindSnake }}.tf" # default
  core_group = "core"    # default
  unresolved = "warning" # default; or "error", "notice", "ignore"
  overrides  = { "kubernetes_manifest.dynamic_crd" = "k8s_apiextensions_custom_resource_definition.tf" }
}
```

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
