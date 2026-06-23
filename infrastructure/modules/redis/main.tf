resource "aws_elasticache_subnet_group" "this" {
  count      = length(var.subnet_ids) > 0 ? 1 : 0
  name       = "${var.name}-${var.environment}-redis-subnet-group"
  subnet_ids = var.subnet_ids

  tags = local.common_tags
}

resource "aws_elasticache_cluster" "this" {
  cluster_id           = "${var.name}-${var.environment}"
  engine               = "redis"
  node_type            = var.node_type
  num_cache_nodes      = var.num_cache_nodes
  parameter_group_name = "default.redis7"
  engine_version       = var.engine_version
  port                 = local.redis_port

  subnet_group_name = length(var.subnet_ids) > 0 ? aws_elasticache_subnet_group.this[0].name : null

  tags = local.common_tags
}
