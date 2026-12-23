# Two documents that belong in the same file.
resource "kubectl_manifest" "pod_monitors" {
  yaml_body = <<-YAML
    apiVersion: monitoring.coreos.com/v1
    kind: PodMonitor
    metadata:
      name: web
    ---
    apiVersion: monitoring.coreos.com/v1
    kind: PodMonitor
    metadata:
      name: worker
  YAML
}
