resource "kubernetes_manifest" "web" {
  manifest = {
    apiVersion = "cert-manager.io/v1"
    kind       = "Certificate"
    metadata   = { name = "web", namespace = var.namespace }
  }
}
