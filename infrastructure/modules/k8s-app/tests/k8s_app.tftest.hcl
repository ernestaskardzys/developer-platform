mock_provider "kubernetes" {}

variables {
  name        = "my-service"
  environment = "staging"
  image       = "registry.example.com/my-service:abc123"
}

# ── Namespace ─────────────────────────────────────────────────────────────────

run "namespace_created_when_non_default_and_create_enabled" {
  command = plan

  variables {
    namespace        = "staging"
    create_namespace = true
  }

  assert {
    condition     = length(kubernetes_namespace.this) == 1
    error_message = "Namespace should be created when namespace != 'default' and create_namespace=true"
  }
}

run "namespace_not_created_for_default_namespace" {
  command = plan

  variables {
    namespace        = "default"
    create_namespace = true
  }

  assert {
    condition     = length(kubernetes_namespace.this) == 0
    error_message = "Namespace should not be created for the 'default' namespace"
  }
}

run "namespace_not_created_when_disabled" {
  command = plan

  variables {
    namespace        = "staging"
    create_namespace = false
  }

  assert {
    condition     = length(kubernetes_namespace.this) == 0
    error_message = "Namespace should not be created when create_namespace=false"
  }
}

# ── Deployment ────────────────────────────────────────────────────────────────

run "deployment_name_matches_app_name" {
  command = plan

  assert {
    condition     = kubernetes_deployment.this.metadata[0].name == "my-service"
    error_message = "Deployment name should match the app name"
  }
}

run "deployment_uses_provided_image" {
  command = plan

  assert {
    condition     = kubernetes_deployment.this.spec[0].template[0].spec[0].container[0].image == "registry.example.com/my-service:abc123"
    error_message = "Deployment should use the provided container image"
  }
}

run "deployment_default_replicas" {
  command = plan

  assert {
    condition     = tostring(kubernetes_deployment.this.spec[0].replicas) == "1"
    error_message = "Default replica count should be 1"
  }
}

run "deployment_custom_replicas" {
  command = plan

  variables {
    replicas = 3
  }

  assert {
    condition     = tostring(kubernetes_deployment.this.spec[0].replicas) == "3"
    error_message = "Replica count should match the provided value"
  }
}

run "deployment_labels_include_app_name" {
  command = plan

  assert {
    condition     = kubernetes_deployment.this.metadata[0].labels["app"] == "my-service"
    error_message = "Deployment labels should include app=<name>"
  }
}

# ── Service ───────────────────────────────────────────────────────────────────

run "service_name_matches_app_name" {
  command = plan

  assert {
    condition     = kubernetes_service.this.metadata[0].name == "my-service"
    error_message = "Service name should match the app name"
  }
}

run "service_exposes_port_80" {
  command = plan

  assert {
    condition     = kubernetes_service.this.spec[0].port[0].port == 80
    error_message = "Service should expose port 80"
  }
}

run "service_targets_container_port" {
  command = plan

  assert {
    condition     = kubernetes_service.this.spec[0].port[0].target_port == "8080"
    error_message = "Service target_port should match the default container_port (8080)"
  }
}

run "service_type_is_clusterip" {
  command = plan

  assert {
    condition     = kubernetes_service.this.spec[0].type == "ClusterIP"
    error_message = "Service type should be ClusterIP"
  }
}
