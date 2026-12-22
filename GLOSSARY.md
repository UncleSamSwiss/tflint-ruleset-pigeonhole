# Pigeonhole

A TFLint ruleset that enforces which file each Terraform block lives in ("every block in its pigeonhole"), using conventions each team configures.

## Language

### Blocks and files

**Provider name**:
The part of a resource or data source type before the first `_` (the whole type if there is none), e.g. `azurerm` for `azurerm_client_config`. Provider aliases and the `provider` meta-argument play no part in it.
_Avoid_: Provider (on its own), provider alias

**Child module**:
A module called through a local `source` (starting with `./` or `../`), as opposed to a registry, git or other remote source.
_Avoid_: Submodule, local module

**Calling module**:
The module that contains the `module` block that calls a child module.
_Avoid_: Parent module, root module (unless it really is the root)

### Manifests

**Manifest**:
A Terraform block that declares one raw Kubernetes object (`kubernetes_manifest` or `kubectl_manifest`), identified by its API group and kind.
_Avoid_: CRD block, YAML resource

**Core group**:
The unnamed Kubernetes API group of objects whose `apiVersion` has no `/` (e.g. `v1` for ConfigMap). It is named `core` in filenames by default.
_Avoid_: Default group, empty group
