# ── Local mode: Docker Kafka (KRaft, no ZooKeeper) ───────────────────────────

resource "docker_image" "kafka" {
  count = var.local_mode && var.local_container ? 1 : 0
  name  = local.kafka_image
}

resource "docker_container" "kafka" {
  count = var.local_mode && var.local_container ? 1 : 0

  image = docker_image.kafka[0].image_id
  name  = "${var.name}-${var.environment}-kafka"

  # KRaft mode (no ZooKeeper) — single-node broker+controller
  env = [
    "KAFKA_NODE_ID=1",
    "KAFKA_PROCESS_ROLES=broker,controller",
    "KAFKA_LISTENERS=PLAINTEXT://:${local.kafka_internal_port},CONTROLLER://:${local.controller_port}",
    "KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://localhost:${var.local_kafka_port}",
    "KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT",
    "KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:${local.controller_port}",
    "KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER",
    "KAFKA_AUTO_CREATE_TOPICS_ENABLE=true",
    "CLUSTER_ID=${local.cluster_id}",
  ]

  ports {
    internal = local.kafka_internal_port
    external = var.local_kafka_port
  }

  restart = "unless-stopped"
}

# Store bootstrap brokers in SSM so apps can look them up the same way in all environments
resource "aws_ssm_parameter" "bootstrap_brokers" {
  name      = "/${var.environment}/${var.name}/kafka/bootstrap-brokers"
  type      = "String"
  value     = var.local_mode ? "localhost:${var.local_kafka_port}" : aws_msk_cluster.this[0].bootstrap_brokers_tls
  overwrite = true

  tags = local.common_tags
}

# ── Cloud mode: AWS MSK ───────────────────────────────────────────────────────

resource "aws_msk_cluster" "this" {
  count = var.local_mode ? 0 : 1

  cluster_name           = "${var.name}-${var.environment}"
  kafka_version          = var.kafka_version
  number_of_broker_nodes = var.number_of_broker_nodes

  broker_node_group_info {
    instance_type   = var.broker_instance_type
    client_subnets  = length(var.subnet_ids) > 0 ? var.subnet_ids : ["subnet-placeholder"]
    security_groups = length(var.security_group_ids) > 0 ? var.security_group_ids : ["sg-placeholder"]

    storage_info {
      ebs_storage_info {
        volume_size = var.ebs_volume_size
      }
    }
  }

  encryption_info {
    encryption_in_transit {
      client_broker = "TLS_PLAINTEXT"
      in_cluster    = true
    }
  }

  tags = local.common_tags
}
