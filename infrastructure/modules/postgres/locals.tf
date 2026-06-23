locals {
  common_tags = merge(var.tags, {
    Module      = "postgres"
    Environment = var.environment
    ManagedBy   = "opentofu"
  })
}
