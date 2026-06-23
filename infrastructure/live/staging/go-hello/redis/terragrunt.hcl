include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/redis-k8s"
}

inputs = {
  namespace        = "staging"
  auth_token       = get_env("REDIS_AUTH_TOKEN_STAGING", "local-dev-only-1234")
  create_resources = false
}
