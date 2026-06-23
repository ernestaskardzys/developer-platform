include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/k8s-app"

  # Import k8s resources that exist in the cluster but have no state entry.
  # Runs before apply; safe to fail (resource already in state = no-op).
  before_hook "import_if_exists" {
    commands = ["apply"]
    execute  = ["bash", "-c",
      "kubectl get deploy go-hello -n staging &>/dev/null && terragrunt import kubernetes_deployment.this staging/go-hello 2>/dev/null || true"
    ]
  }
}

dependency "redis" {
  config_path = "../redis"
}

inputs = {
  name             = "go-hello"
  environment      = "staging"
  namespace        = "staging"
  image            = get_env("APP_IMAGE", "go-hello:local")
  replicas         = 1
  create_namespace = false
  container_port   = 8080

  env_vars = {
    PORT           = "8080"
    ENVIRONMENT    = "staging"
    REDIS_ADDR     = "${dependency.redis.outputs.endpoint}:${dependency.redis.outputs.port}"
    REDIS_PASSWORD = get_env("REDIS_AUTH_TOKEN_STAGING", "local-dev-only-1234")
  }
}
