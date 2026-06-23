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
      "kubectl get deploy ernestas-service -n production &>/dev/null && terragrunt import kubernetes_deployment.this production/ernestas-service 2>/dev/null || true"
    ]
  }
}

inputs = {
  name             = "ernestas-service"
  environment      = "production"
  namespace        = "production"
  image            = get_env("APP_IMAGE", "ernestas-service:local")
  replicas         = 2
  create_namespace = false
  container_port   = 8080

  env_vars = {
    PORT        = "8080"
    ENVIRONMENT = "production"
  }
}
