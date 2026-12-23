module "app" {
  source = "./modules/app"
}

resource "kubernetes_manifest" "misplaced" {
  manifest = {
    apiVersion = "gateway.networking.k8s.io/v1"
    kind       = "HTTPRoute"
    metadata   = { name = "web" }
  }
}

# apiVersion is unknown without a plan and there is no override.
resource "kubernetes_manifest" "unknown" {
  manifest = {
    apiVersion = var.api_version
    kind       = "Thing"
  }
}

variable "api_version" {
  type = string
}

variable "namespace" {
  type = string
}
