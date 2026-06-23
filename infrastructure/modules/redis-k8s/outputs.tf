output "endpoint" {
  description = "Redis service DNS (reachable from within the cluster)"
  value       = "redis.${var.namespace}.svc.cluster.local"
}

output "port" {
  description = "Redis port"
  value       = local.redis_port
}

output "auth_token_k8s_secret_name" {
  description = "Name of the Kubernetes Secret holding the auth token"
  value       = local.secret_name
}
