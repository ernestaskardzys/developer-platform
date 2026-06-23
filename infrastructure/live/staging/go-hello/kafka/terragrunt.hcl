include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/kafka"
}

locals {
  use_localstack = get_env("LOCALSTACK", "false") == "true"
}

inputs = {
  name        = "go-hello"
  environment = "staging"
  kafka_version        = "3.5.1"
  broker_instance_type = "kafka.t3.small"
  number_of_broker_nodes = "2"
  ebs_volume_size      = "20"
  local_container = false
  local_mode      = local.use_localstack
}
