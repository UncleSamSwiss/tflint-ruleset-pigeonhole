locals {
  config_map = {
    apiVersion = "v1"
    kind       = "ConfigMap"
    metadata   = { name = "settings", namespace = var.namespace }
  }
}

resource "kubernetes_manifest" "settings" {
  manifest = local.config_map
}
