# The example configuration of the README and of #1, without `source` and `version`,
# which a local build doesn't use.
plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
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
