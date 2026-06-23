output "deployment_name" {
  description = "Kubernetes Deployment name"
  value       = kubernetes_deployment.this.metadata[0].name
}

output "service_name" {
  description = "Kubernetes Service name"
  value       = kubernetes_service.this.metadata[0].name
}

output "namespace" {
  description = "Kubernetes namespace"
  value       = var.namespace
}
