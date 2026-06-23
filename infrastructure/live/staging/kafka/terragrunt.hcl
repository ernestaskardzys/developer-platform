include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../modules/kafka"

  before_hook "remove_stale_kafka_container" {
    commands = ["apply"]
    execute  = ["bash", "-c",
      "docker rm -f developer-platform-staging-kafka 2>/dev/null || true"
    ]
  }
}

locals {
  use_localstack = get_env("LOCALSTACK", "false") == "true"
}

inputs = {
  name        = "developer-platform"
  environment = "staging"

  kafka_version          = "3.5.1"
  broker_instance_type   = "kafka.t3.small"
  number_of_broker_nodes = 2
  ebs_volume_size        = 20
  local_mode             = local.use_localstack

  tags = {
    Team       = "platform"
    CostCenter = "engineering"
  }
}
