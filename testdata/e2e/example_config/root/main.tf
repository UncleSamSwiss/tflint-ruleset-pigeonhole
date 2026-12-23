terraform {
  required_providers {
    kubernetes = {
      source = "hashicorp/kubernetes"
    }
  }
}

provider "kubernetes" {}

variable "namespace" {
  type = string
}

locals {
  labels = { "app.kubernetes.io/part-of" = "example" }
}
