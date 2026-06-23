locals {
  redis_image  = "redis:${var.image_tag}"
  redis_port   = 6379
  secret_name  = "redis-auth"
  common_labels = {
    app        = "redis"
    managed-by = "opentofu"
  }
}
