# tflint-ruleset-pigeonhole

A [TFLint](https://github.com/terraform-linters/tflint) plugin that enforces which file each Terraform block lives in: every block in its pigeonhole. You choose the convention: which files `provider`, `module` or `output` blocks go in, how a resource's type becomes its file name, where Kubernetes Manifests go, and where Child modules live.

Terms such as Provider name, Child module, Calling module, Manifest and Core group are defined in [GLOSSARY.md](GLOSSARY.md); design decisions are recorded in [docs/adr/](docs/adr).

## Installation

Add the plugin to `.tflint.hcl` and run `tflint --init`:

```hcl
plugin "pigeonhole" {
  enabled = true
  source  = "github.com/UncleSamSwiss/tflint-ruleset-pigeonhole"
  version = "0.1.0"

  # Recommended: fail `tflint --init` unless the release's GitHub artifact attestation verifies.
  signature = "attestation"
}
```

Releases are signed with [GitHub artifact attestations](https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds), so no `signing_key` is needed ([ADR-0003](docs/adr/0003-release-signing-with-artifact-attestations.md)). Without `signature = "attestation"`, TFLint's default (`auto`) also verifies the attestation, but would silently install an unsigned file if no attestation were found. You can check a download yourself with `gh attestation verify <file> --repo UncleSamSwiss/tflint-ruleset-pigeonhole`.

The plugin block has no options of its own. **Every rule is off until a `rule` block enables it** (see [Common to all rules](#common-to-all-rules)), so enabling the plugin alone checks nothing.

**Use `--config` with `--recursive` and `--chdir`.** TFLint looks for `.tflint.hcl` in each module directory, not in the directory it was started from, and silently falls back to its default configuration (which doesn't load this plugin) when it finds none. Pass the shared file explicitly:

```sh
tflint --recursive --config="$PWD/.tflint.hcl"
```

## Example configuration

A complete `.tflint.hcl` that enables all four rules and reproduces the in-house convention this plugin was extracted from. Copy it, then adapt it to your own convention. An [end-to-end test](e2e/example_config_test.go) checks that it lints a conforming tree ([`testdata/e2e/example_config`](testdata/e2e/example_config)) cleanly.

```hcl
plugin "pigeonhole" {
  enabled = true
  source  = "github.com/UncleSamSwiss/tflint-ruleset-pigeonhole"
  version = "0.1.0"
}

rule "pigeonhole_block_file" {
  enabled = true
  files = {
    terraform = ["main.tf", "backend.tf"]   # backend.tf is generated in CI
    provider  = ["main.tf"]
    module    = ["modules.tf"]
    output    = ["outputs.tf"]
    moved     = ["moves.tf"]
    # variable, locals, import, removed, check: not configured = not checked
    # resource and data are owned by pigeonhole_resource_file while it is enabled
  }
}

rule "pigeonhole_resource_file" {
  enabled     = true
  blocks      = ["resource"]                 # default ["resource", "data"]; the original convention didn't check data
  format      = "{{ .Type | trimSuffixRegex \"_v[0-9]+$\" | plural }}.tf"
  data_format = "data_{{ .Provider }}.tf"    # default; only used when "data" is in blocks
  overrides   = { }                          # "type", "type.name", "data.type" or "data.type.name" => filename
  exclude     = []                           # same keys; manifest types are owned by pigeonhole_manifest_file when that rule is enabled
}

rule "pigeonhole_manifest_file" {
  enabled   = true
  format    = "{{ .GroupReversedSnake }}_{{ .KindSnake }}.tf"
  overrides = { "kubectl_manifest.my_dynamic_crd" = "k8s_apiextensions_custom_resource_definition.tf" }
  # core_group = "core"     # default
  # unresolved = "warning"  # default; error | warning | notice | ignore
}

rule "pigeonhole_child_module_dir" {
  enabled    = true
  parent_dir = "modules"          # source must resolve to <caller>/modules/<name>
}
```

With this configuration, a module looks like this:

```
main.tf                     terraform, provider (plus variables and locals, which aren't checked)
backend.tf                  terraform { backend ... }, generated in CI
modules.tf                  module blocks
outputs.tf                  output blocks
moves.tf                    moved blocks
kubernetes_ingresses.tf     resource "kubernetes_ingress_v1" ...
null_resources.tf           resource "null_resource" ...
cert_manager_certificate.tf resource "kubernetes_manifest" ... (cert-manager.io/v1, Certificate)
modules/network/            a Child module, following the same convention
```

## Rules

| Rule | Checks |
|---|---|
| [`pigeonhole_block_file`](#pigeonhole_block_file) | Each configured top-level block type is in one of its allowed files |
| [`pigeonhole_resource_file`](#pigeonhole_resource_file) | Each `resource` (and by default `data`) block is in the file named after its type |
| [`pigeonhole_manifest_file`](#pigeonhole_manifest_file) | Each `kubernetes_manifest` and `kubectl_manifest` is in the file named after its API group and kind |
| [`pigeonhole_child_module_dir`](#pigeonhole_child_module_dir) | Each Child module (`source = "./…"` or `"../…"`) lives in `<calling module>/modules/<name>` |

### Common to all rules

- **Opt-in.** Every rule is disabled by default, also when the plugin is enabled. File placement is a team convention, so nothing is imposed until you enable a rule ([ADR-0002](docs/adr/0002-opt-in-rules-single-owner.md)).
- **`severity`.** Every rule takes `severity = "error" | "warning" | "notice"`, defaulting to `"error"`. TFLint core can't change a rule's severity in config, so each rule reads this option itself. TFLint's JSON output shows `notice` as `info`.
- **One rule per block.** Each block is checked by at most one rule, so a misplaced block is reported once ([ADR-0002](docs/adr/0002-opt-in-rules-single-owner.md)):
  - while `pigeonhole_manifest_file` is enabled, it owns `kubernetes_manifest` and `kubectl_manifest`, and the other rules skip them;
  - while `pigeonhole_resource_file` is enabled, it owns the block kinds in its `blocks` (by default `resource` and `data`), and `pigeonhole_block_file` skips them, even if its `files` lists them;
  - `pigeonhole_block_file` checks what is left.

  An option that names a block another rule owns (for example `files = { resource = [...] }` while `pigeonhole_resource_file` checks resources) is ignored, not an error.
- **File patterns.** Wherever an option takes a file (`files`, `overrides`), it accepts an exact name or a glob, matched against the file's **basename** only, case-sensitively, with Go [`path.Match`](https://pkg.go.dev/path#Match) (`*`, `?`, `[...]`). So `providers*.tf` allows `providers.tf` and `providers.network.tf`. A pattern containing `/` or a malformed glob is a config error.
- **Messages name the target file** (or the allowed files), so you know where to move the block.
- **Modules.** Each module is checked when TFLint lints its own directory: run TFLint in each module, or use `--recursive`. A block with `count` or `for_each` is reported once, not once per instance, and `count = 0` blocks are checked too. Issues can be silenced with `# tflint-ignore: <rule>` as usual.

### `pigeonhole_block_file`

Each configured top-level block type must be in one of its allowed files. Issues are reported at the block's header, for example `module block must be in one of: modules.tf`.

```hcl
rule "pigeonhole_block_file" {
  enabled  = true
  severity = "error" # default
  files = {
    terraform = ["main.tf", "backend.tf"]
    provider  = ["providers*.tf"]
    module    = ["modules.tf"]
    output    = ["outputs.tf"]
  }
}
```

| Option | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Turns the rule on. |
| `severity` | `"error"` | `"error"`, `"warning"` or `"notice"`. |
| `files` | `{}` | A map of block type to its allowed [file patterns](#common-to-all-rules). A block type without an entry isn't checked, so with no `files` the rule checks nothing. |

Block types: `terraform`, `provider`, `module`, `output`, `variable`, `locals`, `data`, `moved`, `import`, `removed`, `check`, `ephemeral` and `resource`. Any other key, or an empty list, is a config error. `resource` and `data` are skipped while `pigeonhole_resource_file` owns them; with `blocks = ["resource"]` there, `data` is checked here as configured.

### `pigeonhole_resource_file`

Each `resource` block must be in the file named by `format`, and each `data` block in the file named by `data_format`. Issues are reported at the block's header, for example `resource "kubernetes_ingress_v1" "app" must be in kubernetes_ingresses.tf`.

```hcl
rule "pigeonhole_resource_file" {
  enabled     = true
  severity    = "error"                 # default
  blocks      = ["resource", "data"]    # default
  format      = "{{ .Type | trimSuffixRegex \"_v[0-9]+$\" | plural }}.tf" # default
  data_format = "data_{{ .Provider }}.tf"                                  # default
  overrides = {
    "helm_release.traefik" = "ingress.tf"
    "data.http"            = "lookups.tf"
  }
  exclude = ["null_resource", "data.azurerm_client_config.current"]
}
```

| Option | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Turns the rule on. |
| `severity` | `"error"` | `"error"`, `"warning"` or `"notice"`. |
| `blocks` | `["resource", "data"]` | The block kinds to check: `"resource"` and/or `"data"`. An empty list means the default. The kinds left out are left to `pigeonhole_block_file`. |
| `format` | `{{ .Type \| trimSuffixRegex "_v[0-9]+$" \| plural }}.tf` | File name of a `resource`, as a [template](#file-name-templates). |
| `data_format` | `data_{{ .Provider }}.tf` | File name of a `data` block, as a [template](#file-name-templates). Only used when `blocks` contains `"data"`. |
| `overrides` | `{}` | A map of [address key](#address-keys) to the file name (or glob) that block must be in, instead of the one its format renders. |
| `exclude` | `[]` | [Address keys](#address-keys) of blocks not to check. |

The default `format` strips a trailing `_vN` from the type and pluralizes it: `kubernetes_ingress_v1` → `kubernetes_ingresses.tf`, `azurerm_storage_management_policy` → `azurerm_storage_management_policies.tf`. Types that are already plural stay as they are (`kubernetes_labels.tf`, `azurerm_storage_account_network_rules.tf`), and `time_rotating` becomes `time_rotatings.tf`. Other layouts:

```hcl
format = "{{ .Type }}.tf"            # one file per type
format = "{{ .Type }}_{{ .Name }}.tf" # one file per resource
```

**Data sources are grouped per provider** by default, not split per type: all of a provider's data sources share one file, so `data "azurerm_client_config"` goes in `data_azurerm.tf` ([ADR-0001](docs/adr/0001-data-sources-grouped-per-provider.md)). `.Provider` is the Provider name, the type prefix before the first `_` (the whole type if there is none, so `data "http"` → `data_http.tf`). Provider aliases and the `provider` meta-argument are ignored: a data source with `provider = azurerm.secondary` still goes in `data_azurerm.tf`. For one file per type, set `data_format = "data_{{ .Type | plural }}.tf"`; to leave data sources unchecked, set `blocks = ["resource"]`.

While `pigeonhole_manifest_file` is enabled, `kubernetes_manifest` and `kubectl_manifest` are left to it. While it is disabled, they are ordinary resources (`kubernetes_manifests.tf`).

#### Address keys

`overrides` and `exclude` use Terraform address style: `type` or `type.name` for a resource, `data.type` or `data.type.name` for a data source, so a data source never collides with a resource of the same type and name. A `type.name` key wins over a `type` key, and `exclude` wins over `overrides`.

#### File name templates

`format` and `data_format` are Go [`text/template`](https://pkg.go.dev/text/template)s rendered with:

- `.Type`: the block's type, e.g. `kubernetes_ingress_v1`
- `.Name`: the block's name label
- `.Provider`: the Provider name, e.g. `kubernetes`

and these functions:

| Function | Does | Example |
|---|---|---|
| `plural` | pluralizes the last word ([go-pluralize](https://github.com/gertd/go-pluralize)) | `kubernetes_ingress` → `kubernetes_ingresses` |
| `trimSuffixRegex "<regex>"` | removes a match of the regex at the end | `trimSuffixRegex "_v[0-9]+$"`: `kubernetes_secret_v1` → `kubernetes_secret` |
| `snake` | snake-cases, keeping acronyms together | `HTTPRoute-x` → `http_route_x` |
| `lower` | lowercases | `Foo` → `foo` |

The template must render a plain file name: an empty result, or one with `/`, `\`, `*`, `?` or `[`, is an error.

### `pigeonhole_manifest_file`

Each Manifest (`kubernetes_manifest` or `kubectl_manifest`) must be in the file named after its API group and kind. Issues are reported at the block's header, for example `kubernetes_manifest "app" must be in cert_manager_certificate.tf`.

```hcl
rule "pigeonhole_manifest_file" {
  enabled    = true
  severity   = "error"   # default
  format     = "{{ .GroupReversedSnake }}_{{ .KindSnake }}.tf" # default
  core_group = "core"    # default
  unresolved = "warning" # default
  overrides = {
    "kubernetes_manifest.dynamic_crd" = "k8s_apiextensions_custom_resource_definition.tf"
    "kubectl_manifest.monitoring"     = "monitoring.tf" # documents of several kinds
  }
}
```

| Option | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Turns the rule on. |
| `severity` | `"error"` | Severity of misplaced Manifests: `"error"`, `"warning"` or `"notice"`. |
| `format` | `{{ .GroupReversedSnake }}_{{ .KindSnake }}.tf` | File name, as a template (see below). |
| `core_group` | `"core"` | Name of the Core group in `.GroupReversedSnake`. |
| `unresolved` | `"warning"` | Severity of [unresolved](#unknown-values) Manifests, independent of `severity`: `"error"`, `"warning"`, `"notice"`, or `"ignore"` to not report them. |
| `overrides` | `{}` | A map of `type.name` (e.g. `kubectl_manifest.my_crd`) to the file name (or glob) of that block. An override always wins over the derived file name, and makes an unresolved Manifest resolved. |

With the default `format`, the group is taken from `apiVersion` (the part before `/`), its top-level domain is dropped, the remaining labels are reversed and snake-cased and joined with `_`, and the snake-cased kind is appended:

| apiVersion | kind | File |
|---|---|---|
| `cert-manager.io/v1` | `ClusterIssuer` | `cert_manager_cluster_issuer.tf` |
| `gateway.networking.k8s.io/v1` | `HTTPRoute` | `k8s_networking_gateway_http_route.tf` |
| `monitoring.coreos.com/v1` | `PodMonitor` | `coreos_monitoring_pod_monitor.tf` |
| `kro.run/v1alpha1` | `ResourceGraphDefinition` | `kro_resource_graph_definition.tf` |
| `v1` (Core group) | `ConfigMap` | `core_config_map.tf` |

Snake-casing keeps acronyms together (`HTTPRoute` → `http_route`, `GRPCRoute` → `grpc_route`), turns `-` into `_` (`cert-manager` → `cert_manager`), and leaves a label that is already lowercase alphanumeric as it is (`k8s` stays `k8s`). A group with a single label (e.g. `apps`) is kept as it is. The Core group (`apiVersion = "v1"`) has no domain, so `core_group` names it.

`format` is a Go [`text/template`](https://pkg.go.dev/text/template) with the [functions above](#file-name-templates) and:

- `.APIVersion`: `cert-manager.io/v1`
- `.Group`: `cert-manager.io`, empty for the Core group
- `.Version`: `v1`
- `.Kind`: `ClusterIssuer`
- `.GroupReversedSnake`: `cert_manager`, or `core_group` for the Core group
- `.KindSnake`: `cluster_issuer`

#### Where `apiVersion` and `kind` come from

- **`kubernetes_manifest`**: `manifest.apiVersion` and `manifest.kind`.
- **`kubectl_manifest`** (`alekc/kubectl` and `gavinbunney/kubectl`): the YAML in `yaml_body`, a heredoc or other string, or `yamlencode({ ... })`.

The evaluated value is used first, so Manifests built from locals resolve.

#### Unknown values

Without a plan, TFLint can't evaluate a map in which any value is unknown (e.g. `metadata = { namespace = var.namespace }`). The rule then reads the expression itself: in a literal `{ ... }` map, the `local.NAME` it refers to, or the argument of a literal `yamlencode(...)`, `apiVersion` and `kind` are evaluated on their own. So `yamlencode({ apiVersion = "v1", kind = "ConfigMap", metadata = { namespace = var.namespace } })` still resolves.

A Manifest is **unresolved** when that still fails: a heredoc with an unknown interpolation (e.g. `${var.namespace}`), a `var.*` or `templatefile(...)` (unknown as a whole), YAML that isn't valid, or a document without `apiVersion` or `kind`. It is reported at the `unresolved` severity, as `cannot determine apiVersion/kind; add an override for "kubectl_manifest.NAME"`. Add an override to name its file.

A `yaml_body` can hold several documents separated by `---`; empty ones are ignored. If every document maps to the same file, the block must be in that file. If they map to different files, the block is unresolved (`its documents belong in different files (a.tf, b.tf)`) until an override names its file.

### `pigeonhole_child_module_dir`

Each Child module (a `module` block whose `source` starts with `./` or `../`) must be in `<calling module dir>/<parent_dir>/<name>`, exactly one level below `parent_dir`. `<name>` can be any directory name and doesn't have to equal the module label, so several `module` blocks can share one Child module. Registry, git and other remote sources are ignored. Issues are reported at the `source` attribute, for example `child module "./network" must be in ./modules/<name>`.

```hcl
rule "pigeonhole_child_module_dir" {
  enabled            = true
  severity           = "error"   # default
  parent_dir         = "modules" # default
  require_own_parent = true      # default
}
```

| Option | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Turns the rule on. |
| `severity` | `"error"` | `"error"`, `"warning"` or `"notice"`. |
| `parent_dir` | `"modules"` | The directory Child modules live in, relative to the Calling module. It may have several levels (`"terraform/modules"`), but must stay inside the Calling module: an empty, absolute or `..` path is a config error. |
| `require_own_parent` | `true` | Strict (`true`): `parent_dir` must belong to the Calling module. Loose (`false`): the directory directly above the Child module only has to be named `parent_dir`. |

| `source`, from the Calling module | Strict | Loose |
|---|---|---|
| `./modules/network` | ok | ok |
| `./network` | reported | reported |
| `./modules/network/subnet` | reported | reported |
| `../sibling/modules/network` | reported | ok |
| `../x` from a module in `modules/` | reported | ok |

## Generated files

A file that a tool writes, such as a `backend.tf` generated in CI or by Terragrunt, can't follow your naming rules if the tool decides its contents. List it as allowed for its block types instead:

```hcl
rule "pigeonhole_block_file" {
  enabled = true
  files = {
    terraform = ["main.tf", "backend.tf"]
    provider  = ["main.tf", "provider_override.tf"]
  }
}
```

For a generated resource or data source, use an `overrides` entry (or `exclude`) of `pigeonhole_resource_file`. Lint the tree with the generated file in place, as it is in CI; locally, the file may be missing, which is fine, since no rule requires a file to exist.

## Autofix

v0.1 has no autofix (`tflint --fix` changes nothing). The TFLint plugin SDK can move a block into another file that already exists, but **can't create a new file**: the fixer only knows the files TFLint loaded, and TFLint opens them without creating them. Since the target file often doesn't exist yet, every message names it instead, so you can move the block yourself.

## Comparison with other plugins

Other plugins put some blocks in fixed files. Pigeonhole differs in that everything is configurable (per block type, with globs), resource file names are templated (pluralized, `_vN` stripped, or `<type>_<name>.tf`), and it covers `moved`, `import`, `removed`, `check` and `terraform` blocks, Kubernetes Manifests and Child module directories. If one of these plugins already does all you need, use it:

| Plugin | What it does | Use it instead if |
|---|---|---|
| [`tflint-ruleset-terraform`](https://github.com/terraform-linters/tflint-ruleset-terraform), rule `terraform_standard_module_structure` | `variable` → `variables.tf`, `output` → `outputs.tf`, and requires `main.tf`/`variables.tf`/`outputs.tf` to exist | you follow the [standard module structure](https://developer.hashicorp.com/terraform/language/modules/develop/structure) and only need those two block types. It is bundled with TFLint, and it is the one to use for **requiring files to exist**, which pigeonhole doesn't do. It combines well with pigeonhole. |
| [`shoppingjaws/tflint-ruleset-file-name-is-resource-name`](https://github.com/shoppingjaws/tflint-ruleset-file-name-is-resource-name) | One regex per block type (variable/module/provider/output/locals/data); resources go in `<type>.tf` | `<type>.tf` is your resource convention and you don't need overrides, pluralization, `moved`/`import`/`removed`/`check`/`terraform` blocks, Manifests or Child module directories. It is the closest match. |
| [`miztch/tflint-ruleset-style-guide`](https://github.com/miztch/tflint-ruleset-style-guide), rule `style_guide_block_placement` | `provider` → `providers.tf`, `terraform` → `terraform.tf`/`backend.tf`, as in the [HashiCorp style guide](https://developer.hashicorp.com/terraform/language/style) | you follow the HashiCorp style guide as is. |
| [`RedeployAB/tflint-ruleset-redeploy`](https://github.com/RedeployAB/tflint-ruleset-redeploy) | Opinionated file rules for provider/output/variable/locals, plus a filename convention | you follow Redeploy's style. |
| [`thespags/tflint-ruleset-naming`](https://github.com/thespags/tflint-ruleset-naming), rule `naming_file` | Derives the file name from a block's **attribute values** | your files are named by what a block contains rather than by its type. That is a different idea from pigeonhole's, which goes by type. |
| [`Azure/tflint-ruleset-basic-ext`](https://github.com/Azure/tflint-ruleset-basic-ext) | `terraform_output_separate`, `terraform_variable_separate`: outputs and variables in their own files | you only want outputs and variables kept apart, with fixed rules. |

Pigeonhole doesn't check the order of blocks or attributes within a file, or comments and headers; leave those to other plugins.

## Development

The only supported development setup is the Nix flake dev shell ([ADR-0004](docs/adr/0004-nix-flake-only-development-setup.md)). It needs [Nix](https://nixos.org/download/) with flakes enabled, and gives you Go, tflint and goreleaser at the versions locked in `flake.lock`, the same ones CI uses:

```sh
nix develop   # a shell with every tool on PATH
```

With [direnv](https://direnv.net/) (and [nix-direnv](https://github.com/nix-community/nix-direnv)), run `direnv allow` once and the shell loads whenever you `cd` into the repo. On Windows, use WSL. Start agents such as `claude` inside the shell so that they get the same tools.

The shell sets `GOTOOLCHAIN=local`, so Go never downloads another toolchain, and `CGO_ENABLED=0`, as it has no C compiler. The `go` line in `go.mod` is only the minimum Go version; `flake.nix` decides the Go actually used. It stays on Go 1.26 (`go_1_26`) for now, like tflint-ruleset-metadata ([#16](https://github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/issues/16) tracks the move to Go 1.27). Dependabot updates `flake.lock`; moving to the next NixOS release or Go version is an edit of `flake.nix`.

Inside the shell:

```sh
make test     # unit tests, plus end-to-end tests if tflint is on PATH
make e2e      # end-to-end tests only (e2e/, harness in internal/e2etest); requires tflint
make build
make install  # build and copy into ~/.tflint.d/plugins
```

The unit tests (`rules/`) run each rule on in-memory files, including the full resource and Manifest name corpora. The end-to-end tests (`e2e/`, harness in `internal/e2etest`) build the plugin and run the real `tflint` with a plain run, `--chdir` and `--recursive` over the fixture trees in `testdata/e2e/`.

The `main` ruleset requires the `build` checks (`tool versions`, `ubuntu-latest`, `windows-latest`, `release-snapshot`) before a PR can merge; admins can bypass it. Bot PRs merge on their own through GitHub's auto-merge: `.github/workflows/automerge.yml` turns it on for Dependabot PRs. PRs that change `.github/workflows/` (the github-actions updates) also need the `AUTOMERGE_TOKEN` secret (see [Secrets](#secrets)).

### Secrets

| Secret | Stored as | Used by | Needed for |
|---|---|---|---|
| `AUTOMERGE_TOKEN` (optional) | Actions secret **and** Dependabot secret | `.github/workflows/automerge.yml` | auto-merging PRs that change `.github/workflows/` |

`AUTOMERGE_TOKEN` is a fine-grained personal access token of a repo admin, with access to this repo and these repository permissions: *Contents*, *Pull requests* and *Workflows*, all read and write (*Metadata* read-only is added automatically). Use a separate token for each tflint ruleset repo, with access to that repo only. It needs both stores because Dependabot-triggered runs only see Dependabot secrets.

- Not set: auto-merge is enabled with `GITHUB_TOKEN`. That works except for PRs that change `.github/workflows/`, which stay open for a manual merge.
- Expired or revoked: `automerge.yml` fails on new Dependabot PRs and none of them auto-merge. Renew the token and set both secrets again, or delete both secrets to fall back to `GITHUB_TOKEN`.

Releases need no secrets: `release.yml` uses only `GITHUB_TOKEN`.

### Releasing

Pushing a tag `vX.Y.Z` (or `vX.Y.Z-rc.N` for a pre-release) builds, attests and publishes a release. The steps, including how to check the release layout locally and that `tflint --init` installs and verifies a release, are in [docs/RELEASING.md](docs/RELEASING.md).

## License

[MPL-2.0](LICENSE)
