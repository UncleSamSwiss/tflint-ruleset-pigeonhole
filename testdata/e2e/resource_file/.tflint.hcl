plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
}

rule "pigeonhole_resource_file" {
  enabled   = true
  severity  = "warning"
  overrides = { "helm_release" = "helm.tf" }
  exclude   = ["null_resource.legacy"]
}
