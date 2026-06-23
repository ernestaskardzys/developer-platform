mock_provider "aws" {}

variables {
  name        = "my-service"
  environment = "staging"
  db_name     = "appdb"
  password    = "supersecretpassword1234"
}

# ── Naming ────────────────────────────────────────────────────────────────────

run "db_instance_identifier_naming" {
  command = plan

  assert {
    condition     = aws_db_instance.this.identifier == "my-service-staging"
    error_message = "DB identifier should be <name>-<environment>"
  }
}

run "ssm_parameter_path_naming" {
  command = plan

  assert {
    condition     = aws_ssm_parameter.db_password.name == "/staging/my-service/postgres/password"
    error_message = "SSM path should be /<environment>/<name>/postgres/password"
  }

  assert {
    condition     = aws_ssm_parameter.db_password.type == "SecureString"
    error_message = "Password SSM parameter should be SecureString type"
  }
}

# ── Subnet group ──────────────────────────────────────────────────────────────

run "subnet_group_absent_without_subnets" {
  command = plan

  variables {
    subnet_ids = []
  }

  assert {
    condition     = length(aws_db_subnet_group.this) == 0
    error_message = "Subnet group should not be created when no subnet_ids are provided"
  }

}

run "subnet_group_created_with_subnets" {
  command = plan

  variables {
    subnet_ids = ["subnet-aaa", "subnet-bbb"]
  }

  assert {
    condition     = length(aws_db_subnet_group.this) == 1
    error_message = "Subnet group should be created when subnet_ids are provided"
  }

  assert {
    condition     = aws_db_subnet_group.this[0].name == "my-service-staging-db-subnet-group"
    error_message = "Subnet group name should be <name>-<environment>-db-subnet-group"
  }
}

# ── Defaults ──────────────────────────────────────────────────────────────────

run "engine_is_postgres" {
  command = plan

  assert {
    condition     = aws_db_instance.this.engine == "postgres"
    error_message = "DB engine should be postgres"
  }
}

run "skip_final_snapshot_is_true" {
  command = plan

  assert {
    condition     = aws_db_instance.this.skip_final_snapshot == true
    error_message = "skip_final_snapshot should be true to allow destroy without a final snapshot"
  }
}

run "default_username_is_postgres" {
  command = plan

  assert {
    condition     = aws_db_instance.this.username == "postgres"
    error_message = "Default username should be 'postgres'"
  }
}
