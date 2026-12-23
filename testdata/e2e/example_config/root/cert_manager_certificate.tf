resource "kubernetes_manifest" "app" {
  manifest = {
    apiVersion = "cert-manager.io/v1"
    kind       = "Certificate"
    metadata = {
      name      = "app"
      namespace = var.namespace
    }
  }
}
