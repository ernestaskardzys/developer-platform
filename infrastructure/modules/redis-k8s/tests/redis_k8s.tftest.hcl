mock_provider "kubernetes" {}

variables {
  namespace  = "staging"
  auth_token = "supersecrettoken1234"
}

# ── create_resources=true (default) ──────────────────────────────────────────

run "creates_secret_deployment_and_service_by_default" {
  command = plan

  assert {
    condition     = length(kubernetes_secret_v1.auth) == 1
    error_message = "Secret should be created when create_resources=true"
  }

  assert {
    condition     = length(kubernetes_deployment.this) == 1
    error_message = "Deployment should be created when create_resources=true"
  }

  assert {
    condition     = length(kubernetes_service.this) == 1
    error_message = "Service should be created when create_resources=true"
  }
}

run "deployment_uses_redis_image" {
  command = plan

  assert {
    condition     = kubernetes_deployment.this[0].spec[0].template[0].spec[0].container[0].image == "redis:7-alpine"
    error_message = "Deployment should use redis:7-alpine by default"
  }
}

run "deployment_custom_image_tag" {
  command = plan

  variables {
    image_tag = "7.2-alpine"
  }

  assert {
    condition     = kubernetes_deployment.this[0].spec[0].template[0].spec[0].container[0].image == "redis:7.2-alpine"
    error_message = "Deployment should use the specified image tag"
  }
}

run "service_exposes_port_6379" {
  command = plan

  assert {
    condition     = kubernetes_service.this[0].spec[0].port[0].port == 6379
    error_message = "Service should expose port 6379"
  }
}

run "service_type_is_clusterip" {
  command = plan

  assert {
    condition     = kubernetes_service.this[0].spec[0].type == "ClusterIP"
    error_message = "Service should be ClusterIP"
  }
}

run "deployment_default_replicas" {
  command = plan

  assert {
    condition     = tostring(kubernetes_deployment.this[0].spec[0].replicas) == "1"
    error_message = "Default replica count should be 1"
  }
}

# ── create_resources=false (reference mode) ───────────────────────────────────

run "create_resources_false_skips_all_k8s_objects" {
  command = plan

  variables {
    create_resources = false
  }

  assert {
    condition     = length(kubernetes_secret_v1.auth) == 0
    error_message = "Secret should not be created when create_resources=false"
  }

  assert {
    condition     = length(kubernetes_deployment.this) == 0
    error_message = "Deployment should not be created when create_resources=false"
  }

  assert {
    condition     = length(kubernetes_service.this) == 0
    error_message = "Service should not be created when create_resources=false"
  }
}

# ── Outputs ───────────────────────────────────────────────────────────────────

run "endpoint_output_is_k8s_service_dns" {
  command = plan

  assert {
    condition     = output.endpoint == "redis.staging.svc.cluster.local"
    error_message = "Endpoint should be redis.<namespace>.svc.cluster.local"
  }
}

run "endpoint_reflects_namespace" {
  command = plan

  variables {
    namespace = "production"
  }

  assert {
    condition     = output.endpoint == "redis.production.svc.cluster.local"
    error_message = "Endpoint should use the configured namespace"
  }
}

run "port_output_is_6379" {
  command = plan

  assert {
    condition     = output.port == 6379
    error_message = "Port output should be 6379"
  }
}

run "secret_name_output" {
  command = plan

  assert {
    condition     = output.auth_token_k8s_secret_name == "redis-auth"
    error_message = "Secret name output should be redis-auth"
  }
}
