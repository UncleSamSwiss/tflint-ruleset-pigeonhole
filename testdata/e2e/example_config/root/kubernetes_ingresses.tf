resource "kubernetes_ingress_v1" "app" {
  metadata {
    name      = "app"
    namespace = var.namespace
  }
}
