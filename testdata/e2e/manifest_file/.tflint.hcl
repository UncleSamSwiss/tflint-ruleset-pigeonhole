plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
}

# Enabled too, to show that it leaves Manifest resources to pigeonhole_manifest_file.
rule "pigeonhole_resource_file" {
  enabled = true
}

rule "pigeonhole_manifest_file" {
  enabled = true
  overrides = {
    "kubernetes_manifest.dynamic_crd" = "crds.tf"
    "kubectl_manifest.dynamic_crd"    = "crds.tf"
    "kubectl_manifest.monitoring"     = "monitoring.tf"
  }
}
