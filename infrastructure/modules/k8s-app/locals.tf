locals {
  common_labels = merge(var.labels, {
    app         = var.name
    environment = var.environment
    managed-by  = "opentofu"
  })

  service_port = 80
}
