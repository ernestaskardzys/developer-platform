variable "namespace" {
  description = "Kubernetes namespace to deploy Redis into"
  type        = string
  default     = "staging"
}

variable "auth_token" {
  description = "Redis password stored in a Kubernetes Secret"
  type        = string
  sensitive   = true
}

variable "replicas" {
  description = "Number of Redis pod replicas"
  type        = number
  default     = 1
}

variable "image_tag" {
  description = "Redis Docker image tag"
  type        = string
  default     = "7-alpine"
}

variable "create_resources" {
  description = "Set false to skip creating k8s resources (use when an app references the shared platform Redis rather than owning its own)"
  type        = bool
  default     = true
}
