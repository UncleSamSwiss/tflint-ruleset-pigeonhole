# The namespace is unknown, so is the whole yamlencode(...); its literal argument
# still names apiVersion and kind.
resource "kubectl_manifest" "grant" {
  yaml_body = yamlencode({
    apiVersion = "gateway.networking.k8s.io/v1beta1"
    kind       = "ReferenceGrant"
    metadata   = { name = "web", namespace = var.namespace }
  })
}
