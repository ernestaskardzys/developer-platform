locals {
  common_tags = merge(var.tags, {
    Module      = "redis"
    Environment = var.environment
    ManagedBy   = "opentofu"
  })

  redis_port = 6379
}
