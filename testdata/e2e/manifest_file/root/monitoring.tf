# Documents that belong in different files, placed by an override.
resource "kubectl_manifest" "monitoring" {
  yaml_body = <<-YAML
    apiVersion: monitoring.coreos.com/v1
    kind: PodMonitor
    metadata:
      name: api
    ---
    apiVersion: monitoring.coreos.com/v1
    kind: PrometheusRule
    metadata:
      name: api
  YAML
}
