locals {
  common_tags = merge(var.tags, {
    Module      = "kafka"
    Environment = var.environment
    ManagedBy   = "opentofu"
  })

  kafka_image         = "apache/kafka:3.7.1"
  kafka_internal_port = 9092
  controller_port     = 9093
  cluster_id          = "MkU3OEVBNTcwNTJENDM2Qk"
}
