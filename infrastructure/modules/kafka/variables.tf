variable "name" {
  description = "Name prefix for all Kafka/MSK resources"
  type        = string
}

variable "environment" {
  description = "Deployment environment (staging, production)"
  type        = string
}

variable "kafka_version" {
  description = "Apache Kafka version"
  type        = string
  default     = "3.5.1"
}

variable "broker_instance_type" {
  description = "MSK broker instance type"
  type        = string
  default     = "kafka.t3.small"
}

variable "number_of_broker_nodes" {
  description = "Total number of broker nodes (must be a multiple of the number of AZs)"
  type        = number
  default     = 2
}

variable "ebs_volume_size" {
  description = "EBS volume size per broker in GB"
  type        = number
  default     = 20
}

variable "subnet_ids" {
  description = "List of subnet IDs for the MSK cluster (one per AZ)"
  type        = list(string)
  default     = []
}

variable "security_group_ids" {
  description = "List of security group IDs for MSK brokers"
  type        = list(string)
  default     = []
}

variable "tags" {
  description = "Additional tags to apply to all resources"
  type        = map(string)
  default     = {}
}

variable "local_mode" {
  description = "Run a local Docker Kafka container instead of MSK (for LocalStack / local dev)"
  type        = bool
  default     = false
}

variable "local_kafka_port" {
  description = "Host port for the local Docker Kafka broker"
  type        = number
  default     = 9092
}

variable "local_container" {
  description = "Create a Docker Kafka container (true = platform level; false = reuse shared platform instance)"
  type        = bool
  default     = true
}
