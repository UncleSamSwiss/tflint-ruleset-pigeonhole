resource "kubernetes_manifest" "dynamic_crd" {
  manifest = jsondecode(var.crd_json)
}

variable "crd_json" {
  type = string
}

resource "kubectl_manifest" "dynamic_crd" {
  yaml_body = var.crd_yaml
}

variable "crd_yaml" {
  type = string
}
