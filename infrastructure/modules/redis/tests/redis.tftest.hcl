mock_provider "aws" {}

variables {
  name        = "my-service"
  environment = "staging"
  auth_token  = "supersecrettoken1234"
}

# ── ElastiCache cluster ───────────────────────────────────────────────────────

run "creates_elasticache_cluster" {
  command = plan

  assert {
    condition     = aws_elasticache_cluster.this.cluster_id == "my-service-staging"
    error_message = "cluster_id should be <name>-<environment>"
  }
}

run "cluster_uses_correct_engine_and_version" {
  command = plan

  assert {
    condition     = aws_elasticache_cluster.this.engine == "redis"
    error_message = "engine should be redis"
  }

  assert {
    condition     = aws_elasticache_cluster.this.engine_version == "7.0"
    error_message = "engine_version default should be 7.0"
  }
}

run "cluster_default_node_type" {
  command = plan

  assert {
    condition     = aws_elasticache_cluster.this.node_type == "cache.t3.micro"
    error_message = "default node_type should be cache.t3.micro"
  }
}

run "subnet_group_absent_without_subnets" {
  command = plan

  variables {
    subnet_ids = []
  }

  assert {
    condition     = length(aws_elasticache_subnet_group.this) == 0
    error_message = "subnet group should not be created when no subnet_ids provided"
  }
}

run "subnet_group_created_with_subnets" {
  command = plan

  variables {
    subnet_ids = ["subnet-aaa", "subnet-bbb"]
  }

  assert {
    condition     = length(aws_elasticache_subnet_group.this) == 1
    error_message = "subnet group should be created when subnet_ids provided"
  }
}
