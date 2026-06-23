resource "aws_ssm_parameter" "db_password" {
  name        = "/${var.environment}/${var.name}/postgres/password"
  description = "Postgres master password for ${var.name} in ${var.environment}"
  type        = "SecureString"
  value       = var.password

  tags = local.common_tags
}

resource "aws_db_subnet_group" "this" {
  count      = length(var.subnet_ids) > 0 ? 1 : 0
  name       = "${var.name}-${var.environment}-db-subnet-group"
  subnet_ids = var.subnet_ids

  tags = local.common_tags
}

resource "aws_db_instance" "this" {
  identifier        = "${var.name}-${var.environment}"
  engine            = "postgres"
  engine_version    = var.engine_version
  instance_class    = var.instance_class
  allocated_storage = var.allocated_storage

  db_name  = var.db_name
  username = var.username
  password = var.password

  db_subnet_group_name = length(var.subnet_ids) > 0 ? aws_db_subnet_group.this[0].name : null

  skip_final_snapshot = true

  tags = local.common_tags
}
