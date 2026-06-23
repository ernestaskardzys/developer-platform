include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../modules/kafka"
}

inputs = {
  name        = "developer-platform"
  environment = "production"

  kafka_version          = "3.5.1"
  broker_instance_type   = "kafka.m5.large"
  number_of_broker_nodes = 3
  ebs_volume_size        = 100

  tags = {
    Team       = "platform"
    CostCenter = "engineering"
  }
}
