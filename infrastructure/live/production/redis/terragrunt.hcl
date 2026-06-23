include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../modules/redis"
}

inputs = {
  name        = "developer-platform"
  environment = "production"

  node_type       = "cache.r6g.large"
  num_cache_nodes = 2
  engine_version  = "7.0"

  auth_token = get_env("REDIS_AUTH_TOKEN_PRODUCTION")

  tags = {
    Team       = "platform"
    CostCenter = "engineering"
  }
}
