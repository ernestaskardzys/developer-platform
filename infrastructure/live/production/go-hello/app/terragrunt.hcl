include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/k8s-app"
}

inputs = {
  name             = "go-hello"
  environment      = "production"
  namespace        = "production"
  image            = get_env("APP_IMAGE", "go-hello:local")
  replicas         = 2
  create_namespace = false
  container_port   = 8080

  env_vars = {
    PORT        = "8080"
    ENVIRONMENT = "production"
  }
}
