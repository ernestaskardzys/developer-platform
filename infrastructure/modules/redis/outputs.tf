output "cluster_id" {
  description = "ElastiCache cluster ID"
  value       = aws_elasticache_cluster.this.cluster_id
}

output "endpoint" {
  description = "Redis endpoint address"
  value       = try(aws_elasticache_cluster.this.cache_nodes[0].address, "")
}

output "port" {
  description = "Redis port"
  value       = aws_elasticache_cluster.this.port
}
