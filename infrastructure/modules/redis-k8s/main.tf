resource "kubernetes_secret_v1" "auth" {
  count = var.create_resources ? 1 : 0

  metadata {
    name      = local.secret_name
    namespace = var.namespace
    labels    = local.common_labels
  }

  data = {
    password = var.auth_token
  }
}

resource "kubernetes_deployment" "this" {
  count = var.create_resources ? 1 : 0

  metadata {
    name      = "redis"
    namespace = var.namespace
    labels    = local.common_labels
  }

  spec {
    replicas = var.replicas

    selector {
      match_labels = { app = "redis" }
    }

    template {
      metadata {
        labels = local.common_labels
      }

      spec {
        container {
          name  = "redis"
          image = local.redis_image

          command = ["/bin/sh", "-c", "exec redis-server --requirepass \"$REDIS_PASSWORD\""]

          port {
            container_port = local.redis_port
          }

          env {
            name = "REDIS_PASSWORD"
            value_from {
              secret_key_ref {
                name = local.secret_name
                key  = "password"
              }
            }
          }

          resources {
            requests = {
              cpu    = "50m"
              memory = "64Mi"
            }
            limits = {
              cpu    = "200m"
              memory = "256Mi"
            }
          }

          liveness_probe {
            exec {
              command = ["/bin/sh", "-c", "redis-cli -a \"$REDIS_PASSWORD\" ping | grep PONG"]
            }
            initial_delay_seconds = 10
            period_seconds        = 15
          }

          readiness_probe {
            exec {
              command = ["/bin/sh", "-c", "redis-cli -a \"$REDIS_PASSWORD\" ping | grep PONG"]
            }
            initial_delay_seconds = 5
            period_seconds        = 10
          }
        }
      }
    }
  }
}

resource "kubernetes_service" "this" {
  count = var.create_resources ? 1 : 0

  metadata {
    name      = "redis"
    namespace = var.namespace
    labels    = local.common_labels
  }

  spec {
    selector = { app = "redis" }
    type     = "ClusterIP"

    port {
      port        = local.redis_port
      target_port = local.redis_port
    }
  }
}
