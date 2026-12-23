variable "crd_yaml" {
  type = string
}

# Built dynamically, so its apiVersion and kind are unknown: the override names its file.
resource "kubectl_manifest" "my_dynamic_crd" {
  yaml_body = var.crd_yaml
}
