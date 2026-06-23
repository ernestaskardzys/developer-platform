include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/redis"
}

inputs = {
  name        = "ernestas-service"
  environment = "production"
  node_type            = "cache.t3.micro"
  num_cache_nodes      = "1"
  engine_version       = "7.0"
  auth_token           = get_env("REDIS_AUTH_TOKEN_PRODUCTION")
}
