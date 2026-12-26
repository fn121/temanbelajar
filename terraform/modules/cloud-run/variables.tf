variable "service_name" {
  type = string
}

variable "region" {
  type = string
}

variable "port" {
  type    = number
  default = 8080
}

variable "env_vars" {
  type    = map(string)
  default = {}
}

variable "secret_env_vars" {
  description = "Map nama env var ke secret_id di Secret Manager"
  type        = map(string)
  default     = {}
}

variable "is_public" {
  type    = bool
  default = true
}
