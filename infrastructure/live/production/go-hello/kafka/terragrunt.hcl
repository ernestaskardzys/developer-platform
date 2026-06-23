include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/kafka"
}

inputs = {
  name        = "go-hello"
  environment = "production"
  kafka_version        = "3.5.1"
  broker_instance_type = "kafka.t3.small"
  number_of_broker_nodes = "2"
  ebs_volume_size      = "20"
}
