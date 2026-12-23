resource "kubernetes_manifest" "dynamic_crd" {
  manifest = jsondecode(var.crd_json)
}

variable "crd_json" {
  type = string
}
