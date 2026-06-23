# Root config — shared provider and backend config.
# Child configs include this with: find_in_parent_folders("root.hcl")

locals {
  # Detect environment from the directory path: live/<env>/<module>/terragrunt.hcl → "<env>"
  path_parts  = split("/", path_relative_to_include())
  environment = local.path_parts[0]

  # LocalStack endpoint — used when LOCALSTACK=true is set
  localstack_endpoint = "http://localhost:4566"
  use_localstack      = get_env("LOCALSTACK", "false") == "true"

  aws_region = get_env("AWS_REGION", "us-east-1")
}

# Remote state — LocalStack S3 locally, real S3 in CI/prod
remote_state {
  backend = "s3"
  generate = {
    path      = "backend.tf"
    if_exists = "overwrite_terragrunt"
  }
  config = {
    bucket         = local.use_localstack ? "developer-platform-tfstate-local" : "developer-platform-tfstate"
    key            = "${path_relative_to_include()}/terraform.tfstate"
    region         = local.aws_region
    encrypt        = !local.use_localstack
    # DynamoDB locking is optional locally — omit when using LocalStack to keep setup simple
    dynamodb_table = local.use_localstack ? null : "developer-platform-tfstate-lock"

    # LocalStack overrides
    endpoint                    = local.use_localstack ? local.localstack_endpoint : null
    skip_credentials_validation = local.use_localstack
    skip_metadata_api_check     = local.use_localstack
    skip_region_validation      = local.use_localstack
    force_path_style            = local.use_localstack
    access_key                  = local.use_localstack ? "test" : null
    secret_key                  = local.use_localstack ? "test" : null
  }
}

# Generate AWS provider with LocalStack support
generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    terraform {
      required_providers {
        aws = {
          source  = "hashicorp/aws"
          version = "~> 6.0"
        }
        kubernetes = {
          source  = "hashicorp/kubernetes"
          version = "~> 3.0"
        }
        docker = {
          source  = "kreuzwerker/docker"
          version = "~> 3.0"
        }
      }
      required_version = ">= 1.6"
    }

    provider "aws" {
      region = "${local.aws_region}"

      %{if local.use_localstack}
      access_key                  = "test"
      secret_key                  = "test"
      skip_credentials_validation = true
      skip_requesting_account_id  = true
      skip_metadata_api_check     = true
      endpoints {
        elasticache = "${local.localstack_endpoint}"
        rds         = "${local.localstack_endpoint}"
        ssm         = "${local.localstack_endpoint}"
        s3          = "${local.localstack_endpoint}"
        iam         = "${local.localstack_endpoint}"
      }
      %{endif}
    }

    provider "kubernetes" {
      config_path    = "~/.kube/config"
      config_context = "kind-developer-platform"
    }

    provider "docker" {
      host = "unix:///var/run/docker.sock"
    }
  EOF
}
