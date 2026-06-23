output "bootstrap_brokers" {
  description = "Kafka bootstrap broker address(es)"
  value       = var.local_mode ? "localhost:${var.local_kafka_port}" : aws_msk_cluster.this[0].bootstrap_brokers_tls
}

output "bootstrap_brokers_ssm_path" {
  description = "SSM Parameter Store path for bootstrap brokers"
  value       = aws_ssm_parameter.bootstrap_brokers.name
}

output "cluster_arn" {
  description = "MSK cluster ARN (empty in local_mode)"
  value       = var.local_mode ? "" : aws_msk_cluster.this[0].arn
}
