mock_provider "aws" {}
mock_provider "docker" {}

variables {
  name        = "my-service"
  environment = "staging"
}

# ── Cloud mode ────────────────────────────────────────────────────────────────

run "cloud_mode_creates_msk_not_docker" {
  command = plan

  variables {
    local_mode = false
  }

  assert {
    condition     = length(aws_msk_cluster.this) == 1
    error_message = "MSK cluster should be created in cloud mode"
  }

  assert {
    condition     = length(docker_container.kafka) == 0
    error_message = "Docker container should not be created in cloud mode"
  }

  assert {
    condition     = length(docker_image.kafka) == 0
    error_message = "Docker image should not be pulled in cloud mode"
  }
}

run "cloud_mode_msk_cluster_naming" {
  command = plan

  variables {
    local_mode = false
  }

  assert {
    condition     = aws_msk_cluster.this[0].cluster_name == "my-service-staging"
    error_message = "MSK cluster_name should be <name>-<environment>"
  }
}

# ── Local mode — with container ───────────────────────────────────────────────

run "local_mode_with_container_creates_docker_not_msk" {
  command = plan

  variables {
    local_mode      = true
    local_container = true
  }

  assert {
    condition     = length(docker_container.kafka) == 1
    error_message = "Docker container should be created in local mode with local_container=true"
  }

  assert {
    condition     = length(docker_image.kafka) == 1
    error_message = "Docker image should be pulled in local mode with local_container=true"
  }

  assert {
    condition     = length(aws_msk_cluster.this) == 0
    error_message = "MSK cluster should not be created in local mode"
  }
}

run "local_mode_docker_container_naming" {
  command = plan

  variables {
    local_mode      = true
    local_container = true
  }

  assert {
    condition     = docker_container.kafka[0].name == "my-service-staging-kafka"
    error_message = "Docker container name should be <name>-<environment>-kafka"
  }
}

# ── Local mode — shared platform (no container) ───────────────────────────────

run "local_mode_no_container_skips_docker_and_msk" {
  command = plan

  variables {
    local_mode      = true
    local_container = false
  }

  assert {
    condition     = length(docker_container.kafka) == 0
    error_message = "Docker container should not be created when local_container=false"
  }

  assert {
    condition     = length(aws_msk_cluster.this) == 0
    error_message = "MSK cluster should not be created in local mode"
  }
}

# ── SSM parameter — always created ───────────────────────────────────────────

run "ssm_parameter_always_created_in_cloud_mode" {
  command = plan

  variables {
    local_mode = false
  }

  assert {
    condition     = aws_ssm_parameter.bootstrap_brokers.name == "/staging/my-service/kafka/bootstrap-brokers"
    error_message = "SSM path should be /<environment>/<name>/kafka/bootstrap-brokers"
  }
}

run "ssm_parameter_always_created_in_local_mode" {
  command = plan

  variables {
    local_mode      = true
    local_container = false
  }

  assert {
    condition     = aws_ssm_parameter.bootstrap_brokers.name == "/staging/my-service/kafka/bootstrap-brokers"
    error_message = "SSM parameter should be created even in local mode without container"
  }
}

# ── Outputs ───────────────────────────────────────────────────────────────────

run "local_mode_bootstrap_brokers_output" {
  command = plan

  variables {
    local_mode      = true
    local_container = false
  }

  assert {
    condition     = output.bootstrap_brokers == "localhost:9092"
    error_message = "bootstrap_brokers output should be 'localhost:9092' in local mode with default port"
  }
}

run "local_mode_custom_port_bootstrap_brokers" {
  command = plan

  variables {
    local_mode       = true
    local_container  = true
    local_kafka_port = 9094
  }

  assert {
    condition     = output.bootstrap_brokers == "localhost:9094"
    error_message = "bootstrap_brokers output should use custom local_kafka_port"
  }
}

run "ssm_path_output" {
  command = plan

  variables {
    local_mode = false
  }

  assert {
    condition     = output.bootstrap_brokers_ssm_path == "/staging/my-service/kafka/bootstrap-brokers"
    error_message = "bootstrap_brokers_ssm_path output should match the SSM parameter name"
  }
}
