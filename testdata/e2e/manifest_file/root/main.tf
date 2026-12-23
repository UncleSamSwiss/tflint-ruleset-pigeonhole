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

# Its documents belong in different files and there is no override.
resource "kubectl_manifest" "mixed" {
  yaml_body = <<-YAML
    apiVersion: cert-manager.io/v1
    kind: Certificate
    ---
    apiVersion: cert-manager.io/v1
    kind: ClusterIssuer
  YAML
}

# yaml_body is unknown without a plan and there is no override.
resource "kubectl_manifest" "dynamic" {
  yaml_body = var.yaml
}

variable "yaml" {
  type = string
}

variable "api_version" {
  type = string
}

variable "namespace" {
  type = string
}
